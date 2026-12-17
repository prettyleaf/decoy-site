package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

// FormState is what a refused or accepted form shows on re-render.
type FormState struct {
	Kind    string // "error" or "ok"
	Message string
	Values  map[string]string
	Errors  map[string]string
}

type formHandler func(w http.ResponseWriter, r *http.Request)

func (s *Server) forms() map[string]formHandler {
	return map[string]formHandler{
		"/login":          s.postLogin,
		"/reset-password": s.postReset,
		"/contact":        s.postContact,
	}
}

const csrfCookie = "__Host-xsrf"

func (s *Server) csrfToken(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(csrfCookie); err == nil && len(c.Value) == 64 {
		return c.Value
	}
	tok := randomHex(32)
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: tok, Path: "/",
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	return tok
}

func csrfValid(r *http.Request, submitted string) bool {
	c, err := r.Cookie(csrfCookie)
	if err != nil || len(c.Value) != 64 {
		return false
	}
	if submitted == "" {
		submitted = r.Header.Get("X-XSRF-Token")
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(submitted)) == 1
}

// readForm accepts urlencoded, multipart or JSON bodies up to 16 KiB.
func readForm(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	out := map[string]string{}
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct == "application/json" {
		var m map[string]any
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			return nil, false
		}
		for k, v := range m {
			if str, ok := v.(string); ok {
				out[k] = str
			}
		}
		return out, true
	}
	if err := r.ParseForm(); err != nil {
		return nil, false
	}
	for k := range r.PostForm {
		out[k] = r.PostForm.Get(k)
	}
	return out, true
}

func wantsJSON(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return strings.Contains(accept, "application/json") || ct == "application/json"
}

// respondForm answers a form either as JSON or by re-rendering its page.
func (s *Server) respondForm(w http.ResponseWriter, r *http.Request, page string, status int, code string, st *FormState) {
	if st.Values != nil { // never echo secrets back
		echo := make(map[string]string, len(st.Values))
		for k, v := range st.Values {
			if k != "password" && k != "_xsrf" {
				echo[k] = v
			}
		}
		st.Values = echo
	}
	if wantsJSON(r) {
		body := map[string]any{"ok": st.Kind == "ok", "message": st.Message}
		if code != "" {
			body["error"] = code
		}
		if len(st.Errors) > 0 {
			body["fields"] = st.Errors
		}
		writeJSON(w, status, body)
		return
	}
	s.render(w, r, status, page, st)
}

// guard runs the checks every form shares. It returns the submitted values,
// or nil after it has already answered.
func (s *Server) guard(w http.ResponseWriter, r *http.Request, page string, perWindow int, window time.Duration) map[string]string {
	vals, ok := readForm(w, r)
	if !ok {
		s.respondForm(w, r, page, http.StatusBadRequest, "bad_request", &FormState{Kind: "error", Message: "We could not read that form. Reload the page and try again."})
		return nil
	}
	keep := vals
	if !csrfValid(r, vals["_xsrf"]) {
		s.respondForm(w, r, page, http.StatusForbidden, "csrf_failed", &FormState{Kind: "error", Message: "Your session expired. Reload the page and try again.", Values: keep})
		return nil
	}
	ok, wait := s.limiter.allow(page+"|"+clientAddr(r), perWindow, window, s.now())
	if !ok {
		mins := int(math.Ceil(wait.Minutes()))
		w.Header().Set("Retry-After", fmt.Sprint(int(math.Ceil(wait.Seconds()))))
		s.respondForm(w, r, page, http.StatusTooManyRequests, "rate_limited", &FormState{Kind: "error", Message: fmt.Sprintf("Too many attempts. Try again in %d %s.", mins, plural(mins, "minute", "minutes")), Values: keep})
		return nil
	}
	return vals
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func validEmail(v string) bool {
	v = strings.TrimSpace(v)
	if len(v) > 254 || !strings.Contains(v, "@") {
		return false
	}
	a, err := mail.ParseAddress(v)
	if err != nil || a.Address != v {
		return false
	}
	domain := v[strings.LastIndexByte(v, '@')+1:]
	return strings.Contains(domain, ".") && !strings.HasSuffix(domain, ".")
}

// pause makes a refusal take as long as a real password check would.
func pause(min, max time.Duration) {
	time.Sleep(min + time.Duration(rand.Int64N(int64(max-min))))
}

func (s *Server) postLogin(w http.ResponseWriter, r *http.Request) {
	vals := s.guard(w, r, "login", 8, 15*time.Minute)
	if vals == nil {
		return
	}
	pw := vals["password"]
	email := strings.TrimSpace(vals["email"])
	errs := map[string]string{}
	if !validEmail(email) {
		errs["email"] = "Enter the email address of your account."
	}
	if pw == "" {
		errs["password"] = "Enter your password."
	}
	if len(errs) > 0 {
		s.respondForm(w, r, "login", http.StatusUnprocessableEntity, "invalid_fields", &FormState{Kind: "error", Message: "Check the highlighted fields.", Values: vals, Errors: errs})
		return
	}
	pause(350*time.Millisecond, 900*time.Millisecond)
	s.respondForm(w, r, "login", http.StatusUnauthorized, "invalid_credentials", &FormState{Kind: "error", Message: "The email or password is incorrect.", Values: vals})
}

func (s *Server) postReset(w http.ResponseWriter, r *http.Request) {
	vals := s.guard(w, r, "reset-password", 5, time.Hour)
	if vals == nil {
		return
	}
	email := strings.TrimSpace(vals["email"])
	if !validEmail(email) {
		s.respondForm(w, r, "reset-password", http.StatusUnprocessableEntity, "invalid_fields", &FormState{Kind: "error", Message: "Check the highlighted field.", Values: vals, Errors: map[string]string{"email": "Enter a valid email address."}})
		return
	}
	pause(200*time.Millisecond, 500*time.Millisecond)
	s.respondForm(w, r, "reset-password", http.StatusAccepted, "", &FormState{Kind: "ok", Message: "If " + email + " has an account, we have sent a link to reset the password. The link works for one hour."})
}

func (s *Server) postContact(w http.ResponseWriter, r *http.Request) {
	vals := s.guard(w, r, "contact", 5, time.Hour)
	if vals == nil {
		return
	}
	errs := map[string]string{}
	if strings.TrimSpace(vals["name"]) == "" {
		errs["name"] = "Tell us who you are."
	}
	if !validEmail(strings.TrimSpace(vals["email"])) {
		errs["email"] = "Enter a work email we can reply to."
	}
	if strings.TrimSpace(vals["company"]) == "" {
		errs["company"] = "Enter your organisation's name."
	}
	switch vals["team"] {
	case "1-10", "11-50", "51-200", "200+":
	default:
		errs["team"] = "Pick the closest size."
	}
	if len([]rune(vals["message"])) > 2000 {
		errs["message"] = "Keep it under 2,000 characters."
	}
	if len(errs) > 0 {
		s.respondForm(w, r, "contact", http.StatusUnprocessableEntity, "invalid_fields", &FormState{Kind: "error", Message: "Check the highlighted fields.", Values: vals, Errors: errs})
		return
	}
	pause(250*time.Millisecond, 600*time.Millisecond)
	s.respondForm(w, r, "contact", http.StatusAccepted, "", &FormState{Kind: "ok", Message: "Thanks, we have your request. We open new organisations every week and will email you when yours is ready."})
}
