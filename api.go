package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

type apiRoute struct {
	methods []string
	public  bool
	handler func(w http.ResponseWriter, r *http.Request)
	cors    bool // browser ingest is allowed from any origin
}

func (s *Server) apiRoutes() map[string]apiRoute {
	return map[string]apiRoute{
		"/api/v1/health":     {methods: []string{"GET", "HEAD"}, public: true, handler: s.apiHealth},
		"/api/v1/edge":       {methods: []string{"GET", "HEAD"}, public: true, handler: s.apiEdge},
		"/api/v1/status":     {methods: []string{"GET", "HEAD"}, public: true, handler: s.apiStatus},
		"/api/v1/auth/login": {methods: []string{"POST"}, public: true, handler: s.apiLogin},
		"/api/v1/me":         {methods: []string{"GET"}},
		"/api/v1/projects":   {methods: []string{"GET", "POST"}},
		"/api/v1/tokens":     {methods: []string{"GET", "POST"}},
		"/api/v1/searches":   {methods: []string{"GET", "POST"}},
		"/v1/events":         {methods: []string{"POST"}, cors: true},
		"/v1/logs":           {methods: []string{"POST"}, cors: true},
		"/v1/batch":          {methods: []string{"POST"}, cors: true},
		"/v1/query":          {methods: []string{"GET", "POST"}, cors: true},
	}
}

var tokenFormat = regexp.MustCompile(`^ek_(live|test)_[A-Za-z0-9]{32}$`)

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Request-Id", randomHex(8))

	p := strings.TrimSuffix(r.URL.Path, "/")
	route, ok := s.apiRoutes()[p]
	if !ok {
		s.apiError(w, r, http.StatusNotFound, "not_found", messageFor(http.StatusNotFound, r))
		return
	}

	if r.Method == http.MethodOptions {
		if route.cors {
			h.Set("Access-Control-Allow-Origin", "*")
			h.Set("Access-Control-Allow-Methods", strings.Join(route.methods, ", ")+", OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Content-Encoding, X-Batch-Id")
			h.Set("Access-Control-Max-Age", "86400")
		}
		h.Set("Allow", strings.Join(route.methods, ", ")+", OPTIONS")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !contains(route.methods, r.Method) {
		h.Set("Allow", strings.Join(route.methods, ", ")+", OPTIONS")
		s.apiError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", messageFor(http.StatusMethodNotAllowed, r))
		return
	}
	if route.cors {
		h.Set("Access-Control-Allow-Origin", "*")
	}
	if r.ContentLength > 1<<20 {
		s.apiError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "Request bodies are limited to 1 MiB. Split the batch and resend.")
		return
	}
	if route.public {
		route.handler(w, r)
		return
	}

	auth := r.Header.Get("Authorization")
	realm := fmt.Sprintf(`Bearer realm="%s"`, s.cfg.value("BRAND"))
	switch {
	case auth == "":
		h.Set("WWW-Authenticate", realm)
		s.apiError(w, r, http.StatusUnauthorized, "missing_token", "Send an ingest or API token as \"Authorization: Bearer <token>\".")
	case !strings.HasPrefix(auth, "Bearer ") || !tokenFormat.MatchString(strings.TrimSpace(auth[7:])):
		h.Set("WWW-Authenticate", realm+`, error="invalid_token", error_description="malformed token"`)
		s.apiError(w, r, http.StatusUnauthorized, "invalid_token", "The token is malformed. Tokens look like ek_live_ followed by 32 letters and digits.")
	default:
		time.Sleep(time.Duration(40+rand.IntN(110)) * time.Millisecond)
		h.Set("WWW-Authenticate", realm+`, error="invalid_token", error_description="unknown or revoked token"`)
		s.apiError(w, r, http.StatusUnauthorized, "invalid_token", "The token is unknown or has been revoked.")
	}
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", fmt.Sprint(len(b)+1))
	w.WriteHeader(status)
	w.Write(append(b, '\n'))
}

func (s *Server) apiError(w http.ResponseWriter, r *http.Request, status int, code, msg string) {
	if w.Header().Get("X-Request-Id") == "" {
		w.Header().Set("X-Request-Id", randomHex(8))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":       code,
			"message":    msg,
			"request_id": w.Header().Get("X-Request-Id"),
		},
	})
}

func codeFor(status int) string {
	switch status {
	case 404:
		return "not_found"
	case 405:
		return "method_not_allowed"
	default:
		return "error"
	}
}

func messageFor(status int, r *http.Request) string {
	switch status {
	case 404:
		return fmt.Sprintf("No route for %s %s.", r.Method, r.URL.Path)
	case 405:
		return fmt.Sprintf("%s is not supported on %s.", r.Method, r.URL.Path)
	default:
		return http.StatusText(status)
	}
}

func (s *Server) apiHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"status":  "ok",
		"region":  s.cfg.value("REGION"),
		"edge":    s.cfg.value("HOST"),
		"version": s.cfg.Version,
		"time":    s.now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) apiEdge(w http.ResponseWriter, r *http.Request) {
	now := s.now().UTC()
	series := make([]int, 5)
	for i := range series {
		series[i] = s.synth.EPS(now.Add(time.Duration(i) * time.Second))
	}
	writeJSON(w, 200, map[string]any{
		"region":            s.cfg.value("REGION"),
		"edge":              s.cfg.value("HOST"),
		"time":              now.Format(time.RFC3339),
		"events_per_second": series[0],
		"next_seconds":      series[1:],
		"accept_p50_ms":     s.synth.AcceptP50(now),
		"accept_p99_ms":     s.synth.AcceptP99(now),
		"rejected_percent":  s.synth.RejectedPct(now),
	})
}

func (s *Server) apiStatus(w http.ResponseWriter, r *http.Request) {
	now := s.now().UTC()
	d := &PageData{Now: now, cfg: s.cfg, synth: s.synth}
	comps := []map[string]any{}
	for _, c := range d.Components() {
		days := []map[string]any{}
		for _, day := range c.Days {
			days = append(days, map[string]any{"date": day.Date.Format("2006-01-02"), "level": day.Level, "minutes": day.Minutes})
		}
		comps = append(comps, map[string]any{"id": c.ID, "name": c.Name, "status": c.Status, "uptime_90d": round3(c.Uptime), "days": days})
	}
	incs := []map[string]any{}
	for _, inc := range d.Incidents() {
		ups := []map[string]any{}
		for _, u := range inc.Updates {
			ups = append(ups, map[string]any{"status": strings.ToLower(u.Status), "body": u.Body, "at": u.At.Format(time.RFC3339)})
		}
		incs = append(incs, map[string]any{
			"id": inc.ID, "name": inc.Title, "component": inc.Component, "impact": inc.Impact,
			"status": "resolved", "started_at": inc.Started.Format(time.RFC3339), "resolved_at": inc.Resolved.Format(time.RFC3339),
			"updates": ups,
		})
	}
	sort.SliceStable(incs, func(i, j int) bool { return incs[i]["started_at"].(string) > incs[j]["started_at"].(string) })
	writeJSON(w, 200, map[string]any{
		"page":       map[string]any{"name": s.cfg.value("BRAND"), "url": "https://" + s.cfg.value("HOST") + "/status", "updated_at": now.Format(time.RFC3339)},
		"status":     map[string]any{"indicator": "none", "description": "All systems operational"},
		"components": comps,
		"incidents":  incs,
	})
}

func round3(v float64) float64 { return float64(int(v*1000+0.5)) / 1000 }

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	vals, ok := readForm(w, r)
	if !ok {
		s.apiError(w, r, http.StatusBadRequest, "bad_request", "Send email and password as JSON.")
		return
	}
	if allowed, wait := s.limiter.allow("api-login|"+clientAddr(r), 8, 15*time.Minute, s.now()); !allowed {
		w.Header().Set("Retry-After", fmt.Sprint(int(wait.Seconds())+1))
		s.apiError(w, r, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Try again later.")
		return
	}
	if !validEmail(vals["email"]) || vals["password"] == "" {
		s.apiError(w, r, http.StatusUnprocessableEntity, "invalid_fields", "email and password are required.")
		return
	}
	pause(350*time.Millisecond, 900*time.Millisecond)
	s.apiError(w, r, http.StatusUnauthorized, "invalid_credentials", "Incorrect email or password.")
}

// ---------------------------------------------------------------------------
// robots.txt, sitemap.xml, security.txt

func (s *Server) wellKnown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		s.errorPage(w, r, http.StatusMethodNotAllowed)
		return
	}
	host := s.cfg.value("HOST")
	now := s.now().UTC()
	var body, ctype string
	switch r.URL.Path {
	case "/robots.txt":
		ctype = "text/plain; charset=utf-8"
		body = "User-agent: *\nDisallow: /api/\nDisallow: /v1/\nDisallow: /login\nDisallow: /reset-password\n\nSitemap: https://" + host + "/sitemap.xml\n"
	case "/sitemap.xml":
		ctype = "application/xml; charset=utf-8"
		paths := make([]string, 0, len(pageRoutes))
		for p := range pageRoutes {
			if p != "/login" && p != "/reset-password" {
				paths = append(paths, p)
			}
		}
		sort.Strings(paths)
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
		for _, p := range paths {
			fmt.Fprintf(&b, "  <url><loc>https://%s%s</loc></url>\n", host, p)
		}
		b.WriteString("</urlset>\n")
		body = b.String()
	default: // security.txt
		if r.URL.Path == "/security.txt" {
			http.Redirect(w, r, "/.well-known/security.txt", http.StatusMovedPermanently)
			return
		}
		ctype = "text/plain; charset=utf-8"
		exp := now.AddDate(0, 0, 180).Truncate(24 * time.Hour)
		body = "Contact: mailto:" + s.cfg.value("EMAIL") + "\nExpires: " + exp.Format(time.RFC3339) +
			"\nPreferred-Languages: en\nCanonical: https://" + host + "/.well-known/security.txt\nPolicy: https://" + host + "/legal/terms#security\n"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	if r.Method == http.MethodHead {
		return
	}
	fmt.Fprint(w, body)
}
