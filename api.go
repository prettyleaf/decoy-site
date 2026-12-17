package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type apiRoute struct {
	methods []string
	public  bool
	handler func(w http.ResponseWriter, r *http.Request)
}

func (s *Server) apiRoutes() map[string]apiRoute {
	return map[string]apiRoute{
		"/api/v1/health":     {methods: []string{"GET", "HEAD"}, public: true, handler: s.apiHealth},
		"/api/v1/region":     {methods: []string{"GET", "HEAD"}, public: true, handler: s.apiRegion},
		"/api/v1/status":     {methods: []string{"GET", "HEAD"}, public: true, handler: s.apiStatus},
		"/api/v1/auth/login": {methods: []string{"POST"}, public: true, handler: s.apiLogin},
		"/api/v1/user":       {methods: []string{"GET", "PATCH"}},
		"/api/v1/orgs":       {methods: []string{"GET"}},
		"/api/v1/tokens":     {methods: []string{"GET", "POST"}},
		"/api/v1/mirrors":    {methods: []string{"GET"}},
		"/api/v1/packages":   {methods: []string{"GET"}},
		"/api/v1/pins":       {methods: []string{"GET", "POST", "DELETE"}},
		"/api/v1/audit-log":  {methods: []string{"GET"}},
	}
}

// Access tokens: "mt_" and 40 letters and digits.
var tokenFormat = regexp.MustCompile(`^mt_[A-Za-z0-9]{40}$`)

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Trace-Id", traceID())

	p := strings.TrimSuffix(r.URL.Path, "/")
	route, ok := s.apiRoutes()[p]
	if !ok {
		s.apiError(w, r, http.StatusNotFound, "not_found", "Not found", messageFor(http.StatusNotFound, r))
		return
	}
	if r.Method == http.MethodOptions {
		h.Set("Allow", strings.Join(route.methods, ", ")+", OPTIONS")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !contains(route.methods, r.Method) {
		h.Set("Allow", strings.Join(route.methods, ", ")+", OPTIONS")
		s.apiError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", messageFor(http.StatusMethodNotAllowed, r))
		return
	}
	if r.ContentLength > 256<<10 {
		s.apiError(w, r, http.StatusRequestEntityTooLarge, "request_too_large", "Request too large", "API request bodies are limited to 256 KiB.")
		return
	}
	if route.public {
		route.handler(w, r)
		return
	}

	auth := r.Header.Get("Authorization")
	switch {
	case auth == "":
		h.Set("WWW-Authenticate", `Bearer realm="api"`)
		s.apiError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication required", "Send an access token as \"Authorization: Bearer <token>\". Create tokens in the dashboard under Settings, Access tokens.")
	case !strings.HasPrefix(auth, "Bearer ") || !tokenFormat.MatchString(strings.TrimSpace(auth[7:])):
		h.Set("WWW-Authenticate", `Bearer realm="api", error="invalid_token"`)
		s.apiError(w, r, http.StatusUnauthorized, "invalid_token", "Invalid access token", "Access tokens start with mt_ followed by 40 letters and digits.")
	default:
		time.Sleep(time.Duration(30+rand.IntN(90)) * time.Millisecond)
		h.Set("WWW-Authenticate", `Bearer realm="api", error="invalid_token"`)
		s.apiError(w, r, http.StatusUnauthorized, "invalid_token", "Invalid access token", "This token is expired, revoked or does not exist.")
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

func traceID() string { return randomHex(12) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.WriteHeader(status)
	w.Write(b)
}

// apiError answers in the API's error format: a list of errors, each with
// the status as a string, a machine code, a title and a detail.
func (s *Server) apiError(w http.ResponseWriter, r *http.Request, status int, code, title, detail string) {
	if w.Header().Get("X-Trace-Id") == "" {
		w.Header().Set("X-Trace-Id", traceID())
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]any{
		"errors": []map[string]any{{
			"status": strconv.Itoa(status),
			"code":   code,
			"title":  title,
			"detail": detail,
		}},
		"trace_id": w.Header().Get("X-Trace-Id"),
	})
}

func codeFor(status int) (string, string) {
	switch status {
	case 404:
		return "not_found", "Not found"
	case 405:
		return "method_not_allowed", "Method not allowed"
	default:
		return "error", http.StatusText(status)
	}
}

func messageFor(status int, r *http.Request) string {
	switch status {
	case 404:
		return fmt.Sprintf("Nothing at %s.", r.URL.Path)
	case 405:
		return fmt.Sprintf("%s is not allowed on %s.", r.Method, r.URL.Path)
	default:
		return http.StatusText(status)
	}
}

func (s *Server) apiHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"ok":      true,
		"region":  s.cfg.value("REGION"),
		"host":    s.cfg.value("HOST"),
		"version": s.cfg.Version,
		"now":     s.now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) apiRegion(w http.ResponseWriter, r *http.Request) {
	now := s.now().UTC()
	d := &PageData{Now: now, cfg: s.cfg, synth: s.synth}
	ecos := []map[string]any{}
	for _, e := range d.Ecosystems() {
		ecos = append(ecos, map[string]any{
			"id": e.ID, "path": e.Path, "upstream": e.Upstream,
			"objects": e.Objects, "last_sync": e.LastSync.Format(time.RFC3339),
		})
	}
	writeJSON(w, 200, map[string]any{
		"region":              s.cfg.value("REGION"),
		"host":                s.cfg.value("HOST"),
		"now":                 now.Format(time.RFC3339),
		"requests_per_second": s.synth.RPS(now),
		"egress_mbps":         round1(s.synth.EgressMbps(now)),
		"cache_hit_percent":   round1(s.synth.HitRate(now)),
		"ttfb_p50_ms":         s.synth.TTFB(now),
		"ecosystems":          ecos,
	})
}

func round1(v float64) float64 { return float64(int(v*10+0.5)) / 10 }
func round3(v float64) float64 { return float64(int(v*1000+0.5)) / 1000 }

func (s *Server) apiStatus(w http.ResponseWriter, r *http.Request) {
	now := s.now().UTC()
	d := &PageData{Now: now, cfg: s.cfg, synth: s.synth}
	comps := []map[string]any{}
	for _, c := range d.Components() {
		days := []map[string]any{}
		for _, day := range c.Days {
			if day.Level != "ok" {
				days = append(days, map[string]any{"date": day.Date.Format("2006-01-02"), "impact": day.Level, "minutes": day.Minutes})
			}
		}
		comps = append(comps, map[string]any{"id": c.ID, "name": c.Name, "state": c.Status, "uptime_90d": round3(c.Uptime), "degraded_days": days})
	}
	incs := []map[string]any{}
	for _, inc := range d.Incidents() {
		ups := []map[string]any{}
		for _, u := range inc.Updates {
			ups = append(ups, map[string]any{"state": strings.ToLower(u.Status), "message": u.Body, "posted_at": u.At.Format(time.RFC3339)})
		}
		incs = append(incs, map[string]any{
			"id": inc.ID, "title": inc.Title, "component": inc.Component, "impact": inc.Impact,
			"state": "resolved", "began_at": inc.Started.Format(time.RFC3339), "resolved_at": inc.Resolved.Format(time.RFC3339),
			"updates": ups,
		})
	}
	sort.SliceStable(incs, func(i, j int) bool { return incs[i]["began_at"].(string) > incs[j]["began_at"].(string) })
	writeJSON(w, 200, map[string]any{
		"region":     s.cfg.value("REGION"),
		"updated_at": now.Format(time.RFC3339),
		"overall":    "operational",
		"components": comps,
		"incidents":  incs,
	})
}

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	vals, ok := readForm(w, r)
	if !ok {
		s.apiError(w, r, http.StatusBadRequest, "bad_request", "Bad request", "Send email and password as JSON.")
		return
	}
	if allowed, wait := s.limiter.allow("api-login|"+clientAddr(r), 8, 15*time.Minute, s.now()); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		s.apiError(w, r, http.StatusTooManyRequests, "rate_limited", "Too many requests", "Too many sign-in attempts. Try again later.")
		return
	}
	if !validEmail(vals["email"]) || vals["password"] == "" {
		s.apiError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Validation failed", "email and password are required.")
		return
	}
	pause(300*time.Millisecond, 850*time.Millisecond)
	s.apiError(w, r, http.StatusUnauthorized, "invalid_credentials", "Invalid credentials", "The email or password is incorrect.")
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
		ctype = "text/plain"
		body = "User-agent: *\nAllow: /$\nAllow: /docs/\nAllow: /status\nAllow: /changelog\nDisallow: /api/\nDisallow: /npm/\nDisallow: /pypi/\nDisallow: /go/\nDisallow: /v2/\n\nSitemap: https://" + host + "/sitemap.xml\n"
	case "/sitemap.xml":
		ctype = "text/xml; charset=utf-8"
		paths := make([]string, 0, len(pageRoutes))
		for p := range pageRoutes {
			if p != "/login" && p != "/reset-password" {
				paths = append(paths, p)
			}
		}
		sort.Strings(paths)
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
		mod := now.AddDate(0, 0, -int(s.synth.h(40)%9)).Format("2006-01-02")
		for _, p := range paths {
			fmt.Fprintf(&b, "<url><loc>https://%s%s</loc><lastmod>%s</lastmod></url>\n", host, p, mod)
		}
		b.WriteString("</urlset>\n")
		body = b.String()
	default: // security.txt
		if r.URL.Path == "/security.txt" {
			http.Redirect(w, r, "/.well-known/security.txt", http.StatusMovedPermanently)
			return
		}
		ctype = "text/plain"
		exp := now.AddDate(1, 0, 0).Truncate(24 * time.Hour)
		body = "Contact: mailto:" + s.cfg.value("EMAIL") + "\nExpires: " + exp.Format(time.RFC3339) +
			"\nPreferred-Languages: en\nCanonical: https://" + host + "/.well-known/security.txt\n"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "max-age=600")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	if r.Method == http.MethodHead {
		return
	}
	fmt.Fprint(w, body)
}
