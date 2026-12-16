package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type staticFile struct {
	body  []byte
	ctype string
	etag  string
	cache string
}

type Server struct {
	cfg     *Config
	synth   *Synth
	pages   map[string]*template.Template // page name -> template set
	static  map[string]*staticFile        // URL path -> file
	limiter *limiter
	now     func() time.Time
}

// Pages served by GET. Path -> template name under templates/pages.
var pageRoutes = map[string]string{
	"/":                    "index",
	"/docs/":               "docs/index",
	"/docs/quickstart":     "docs/quickstart",
	"/docs/sending-events": "docs/sending-events",
	"/docs/api":            "docs/api",
	"/docs/limits":         "docs/limits",
	"/status":              "status",
	"/changelog":           "changelog",
	"/contact":             "contact",
	"/login":               "login",
	"/reset-password":      "reset-password",
	"/legal/privacy":       "legal/privacy",
	"/legal/terms":         "legal/terms",
}

// Paths a real product would have behind sign-in or under another name.
var redirects = map[string]string{
	"/signup":          "/contact#access",
	"/sign-up":         "/contact#access",
	"/register":        "/contact#access",
	"/join":            "/contact#access",
	"/pricing":         "/contact#access",
	"/signin":          "/login",
	"/sign-in":         "/login",
	"/logout":          "/login",
	"/forgot-password": "/reset-password",
	"/privacy":         "/legal/privacy",
	"/terms":           "/legal/terms",
	"/index.html":      "/",
	"/docs/index.html": "/docs/",
}

var behindLogin = map[string]bool{
	"/dashboard": true, "/app": true, "/account": true, "/settings": true,
	"/projects": true, "/billing": true, "/tokens": true, "/search": true,
}

func newServer(cfg *Config) (*Server, error) {
	s := &Server{
		cfg:     cfg,
		synth:   &Synth{seed: cfg.Seed, cfg: cfg},
		pages:   map[string]*template.Template{},
		static:  map[string]*staticFile{},
		limiter: newLimiter(),
		now:     time.Now,
	}
	if err := s.loadTemplates(); err != nil {
		return nil, err
	}
	if err := s.loadStatic(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) readText(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return s.cfg.substitute(string(b)), nil
}

func (s *Server) loadTemplates() error {
	dir := filepath.Join(s.cfg.Root, "templates")
	base := template.New("").Funcs(s.funcs())
	partials, err := filepath.Glob(filepath.Join(dir, "_*.html"))
	if err != nil {
		return err
	}
	sort.Strings(partials)
	for _, p := range partials {
		txt, err := s.readText(p)
		if err != nil {
			return err
		}
		if _, err := base.New(filepath.Base(p)).Parse(txt); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
	}
	pagesDir := filepath.Join(dir, "pages")
	return filepath.WalkDir(pagesDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		name := strings.TrimSuffix(filepath.ToSlash(strings.TrimPrefix(p, pagesDir+string(filepath.Separator))), ".html")
		txt, err := s.readText(p)
		if err != nil {
			return err
		}
		t, err := base.Clone()
		if err != nil {
			return err
		}
		if _, err := t.New(name).Parse(txt); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		s.pages[name] = t
		return nil
	})
}

func (s *Server) loadStatic() error {
	dir := filepath.Join(s.cfg.Root, "static")
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, dir))
		if strings.HasPrefix(path.Base(rel), ".") || strings.HasPrefix(path.Base(rel), "LICENSE") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		ext := path.Ext(rel)
		if ext == ".css" || ext == ".js" || ext == ".svg" || ext == ".webmanifest" || ext == ".txt" {
			b = []byte(s.cfg.substitute(string(b)))
		}
		ct := mime.TypeByExtension(ext)
		switch ext {
		case ".woff2":
			ct = "font/woff2"
		case ".webmanifest":
			ct = "application/manifest+json"
		case ".ico":
			ct = "image/vnd.microsoft.icon"
		}
		if ct == "" {
			ct = "application/octet-stream"
		}
		sum := sha256.Sum256(b)
		cache := "public, max-age=3600"
		if ext == ".woff2" || ext == ".png" || ext == ".ico" {
			cache = "public, max-age=604800"
		}
		f := &staticFile{body: b, ctype: ct, etag: `"` + hex.EncodeToString(sum[:8]) + `"`, cache: cache}
		// Icons and the manifest live at the root, everything else under /static/.
		switch rel {
		case "/favicon.ico", "/favicon.svg", "/apple-touch-icon.png", "/site.webmanifest":
			s.static[rel] = f
		default:
			s.static["/static"+rel] = f
		}
		return nil
	})
}

// ---------------------------------------------------------------------------
// HTTP

func (s *Server) Handler() http.Handler {
	return s.headers(http.HandlerFunc(s.route))
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), interest-cohort=()")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; font-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		if !s.cfg.AccessLog {
			next.ServeHTTP(w, r)
			return
		}
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		start := time.Now()
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path

	switch {
	case p == "/healthz":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		fmt.Fprintln(w, "ok")
		return
	case strings.HasPrefix(p, "/api/") || p == "/api" || strings.HasPrefix(p, "/v1/") || p == "/v1":
		s.api(w, r)
		return
	case p == "/robots.txt", p == "/sitemap.xml", p == "/.well-known/security.txt", p == "/security.txt":
		s.wellKnown(w, r)
		return
	}

	if f, ok := s.static[p]; ok {
		s.serveStatic(w, r, f)
		return
	}

	if to, ok := redirects[p]; ok {
		s.onlyGet(w, r, func() { http.Redirect(w, r, to, http.StatusFound) })
		return
	}
	if behindLogin[strings.TrimSuffix(p, "/")] || strings.HasPrefix(p, "/dashboard/") || strings.HasPrefix(p, "/projects/") {
		s.onlyGet(w, r, func() { http.Redirect(w, r, "/login?next="+url.QueryEscape(p), http.StatusFound) })
		return
	}

	name, ok := pageRoutes[p]
	if !ok {
		// Canonical slashes: /docs -> /docs/, /status/ -> /status.
		if alt := toggleSlash(p); alt != "" {
			if _, ok := pageRoutes[alt]; ok {
				s.onlyGet(w, r, func() { http.Redirect(w, r, alt, http.StatusMovedPermanently) })
				return
			}
		}
		s.errorPage(w, r, http.StatusNotFound)
		return
	}

	if r.Method == http.MethodPost {
		if handler, ok := s.forms()[p]; ok {
			handler(w, r)
			return
		}
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		allow := "GET, HEAD"
		if _, ok := s.forms()[p]; ok {
			allow = "GET, HEAD, POST"
		}
		w.Header().Set("Allow", allow)
		s.errorPage(w, r, http.StatusMethodNotAllowed)
		return
	}
	s.render(w, r, http.StatusOK, name, nil)
}

func (s *Server) onlyGet(w http.ResponseWriter, r *http.Request, fn func()) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		s.errorPage(w, r, http.StatusMethodNotAllowed)
		return
	}
	fn()
}

func toggleSlash(p string) string {
	if p == "/" {
		return ""
	}
	if strings.HasSuffix(p, "/") {
		return strings.TrimSuffix(p, "/")
	}
	return p + "/"
}

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request, f *staticFile) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		s.errorPage(w, r, http.StatusMethodNotAllowed)
		return
	}
	h := w.Header()
	h.Set("Content-Type", f.ctype)
	h.Set("Cache-Control", f.cache)
	h.Set("ETag", f.etag)
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, f.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Length", fmt.Sprint(len(f.body)))
	if r.Method == http.MethodHead {
		return
	}
	w.Write(f.body)
}

// ---------------------------------------------------------------------------
// Pages

type PageData struct {
	Path    string
	Name    string
	Now     time.Time
	CSRF    string
	Form    *FormState
	Status  int
	Next    string
	Version string
	cfg     *Config
	synth   *Synth
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, name string, form *FormState) {
	t, ok := s.pages[name]
	if !ok {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	d := &PageData{
		Path:    r.URL.Path,
		Name:    name,
		Now:     s.now().UTC(),
		Form:    form,
		Status:  status,
		Version: s.cfg.Version,
		cfg:     s.cfg,
		synth:   s.synth,
	}
	if next := r.URL.Query().Get("next"); strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
		d.Next = next
	}
	if _, hasForm := s.forms()[r.URL.Path]; hasForm {
		d.CSRF = s.csrfToken(w, r)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "_layout.html", d); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	if d.CSRF != "" || name == "index" || name == "status" {
		h.Set("Cache-Control", "no-store")
	} else {
		h.Set("Cache-Control", "public, max-age=300")
	}
	h.Set("Content-Length", fmt.Sprint(buf.Len()))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		w.Write(buf.Bytes())
	}
}

func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, status int) {
	// A JSON client gets JSON even outside the API.
	if strings.Contains(r.Header.Get("Accept"), "application/json") && !strings.Contains(r.Header.Get("Accept"), "text/html") {
		s.apiError(w, r, status, codeFor(status), messageFor(status, r))
		return
	}
	s.render(w, r, status, "error", nil)
}

// ---------------------------------------------------------------------------
// Rate limiting (in memory, per client address)

type limiter struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	clean time.Time
}

func newLimiter() *limiter { return &limiter{hits: map[string][]time.Time{}} }

// allow records a hit for key and reports whether it is within max hits per
// window, and if not, how long until the oldest hit expires.
func (l *limiter) allow(key string, max int, window time.Duration, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.clean) > 10*time.Minute {
		for k, v := range l.hits {
			if len(v) == 0 || now.Sub(v[len(v)-1]) > 2*time.Hour {
				delete(l.hits, k)
			}
		}
		l.clean = now
	}
	v := l.hits[key]
	kept := v[:0]
	for _, t := range v {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= max {
		l.hits[key] = kept
		return false, window - now.Sub(kept[0])
	}
	l.hits[key] = append(kept, now)
	return true, 0
}

// clientAddr is the address nginx reports, falling back to the socket peer.
// Used only as a rate-limit key in memory; never logged or stored.
func clientAddr(r *http.Request) string {
	if v := r.Header.Get("X-Real-IP"); v != "" {
		return v
	}
	host := r.RemoteAddr
	if i := strings.LastIndexByte(host, ':'); i > 0 {
		host = host[:i]
	}
	return host
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
