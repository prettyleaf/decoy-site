package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := &Config{
		Root:    "web",
		Version: "2.19.3",
		Seed:    42,
		Values: map[string]string{
			"BRAND": "Testbrand", "HOST": "edge.test", "REGION": "eu-test-1",
			"CITY": "Testcity", "EMAIL": "hi@edge.test", "COMPANY": "Test Ltd",
		},
	}
	s, err := newServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 16, 14, 30, 0, 0, time.UTC) }
	return s
}

func do(s *Server, method, target string, body io.Reader, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, body)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestPagesRender(t *testing.T) {
	s := testServer(t)
	for path := range pageRoutes {
		w := do(s, "GET", path, nil, nil)
		if w.Code != 200 {
			t.Errorf("%s: status %d", path, w.Code)
		}
		if strings.Contains(w.Body.String(), "CHANGEME_") {
			t.Errorf("%s: placeholder left in output", path)
		}
		if !strings.Contains(w.Body.String(), "Testbrand") && !strings.Contains(w.Body.String(), "TESTBRAND") {
			t.Errorf("%s: brand missing", path)
		}
	}
}

func TestStatusCodes(t *testing.T) {
	s := testServer(t)
	cases := []struct {
		method, path string
		want         int
	}{
		{"GET", "/docs", 301},
		{"GET", "/status/", 301},
		{"GET", "/signup", 302},
		{"GET", "/dashboard", 302},
		{"GET", "/wp-login.php", 404},
		{"DELETE", "/", 405},
		{"PUT", "/login", 405},
		{"GET", "/healthz", 200},
		{"GET", "/robots.txt", 200},
		{"GET", "/.well-known/security.txt", 200},
		{"GET", "/favicon.ico", 200},
		{"GET", "/api/v1/health", 200},
		{"GET", "/api/v1/status", 200},
		{"GET", "/api/v1/unknown", 404},
		{"GET", "/v1/events", 405},
		{"POST", "/v1/events", 401},
		{"OPTIONS", "/v1/batch", 204},
	}
	for _, c := range cases {
		if w := do(s, c.method, c.path, nil, nil); w.Code != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, w.Code, c.want)
		}
	}
}

func TestAPIAuth(t *testing.T) {
	s := testServer(t)
	w := do(s, "POST", "/v1/events", nil, nil)
	if !strings.HasPrefix(w.Header().Get("WWW-Authenticate"), `Bearer realm="Testbrand"`) {
		t.Errorf("missing WWW-Authenticate: %q", w.Header().Get("WWW-Authenticate"))
	}
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error.Code != "missing_token" {
		t.Errorf("code %q", body.Error.Code)
	}
	w = do(s, "POST", "/v1/events", nil, map[string]string{"Authorization": "Bearer nope"})
	json.Unmarshal(w.Body.Bytes(), &body)
	if w.Code != 401 || body.Error.Code != "invalid_token" {
		t.Errorf("malformed token: %d %q", w.Code, body.Error.Code)
	}
}

func TestLoginNeverSucceeds(t *testing.T) {
	s := testServer(t)
	w := do(s, "GET", "/login", nil, nil)
	cookie := w.Result().Cookies()[0]
	tok := regexp.MustCompile(`name="csrf_token" value="([0-9a-f]{64})"`).FindStringSubmatch(w.Body.String())[1]

	form := url.Values{"csrf_token": {tok}, "email": {"a@example.com"}, "password": {"hunter2"}}
	r := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	if rec.Code != 401 || !strings.Contains(rec.Body.String(), "Incorrect email or password.") {
		t.Errorf("login: %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Error("password echoed back")
	}

	// Without the cookie the token is refused.
	r = httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	if rec.Code != 403 {
		t.Errorf("csrf: %d", rec.Code)
	}
}

func TestSynthStable(t *testing.T) {
	s := &Synth{seed: 7}
	at := time.Date(2026, 12, 16, 14, 0, 0, 0, time.UTC)
	if s.EPS(at) != s.EPS(at) {
		t.Fatal("EPS not deterministic")
	}
	for _, inc := range s.Incidents(at) {
		if !inc.Resolved.Before(at) {
			t.Errorf("incident %s still running", inc.ID)
		}
	}
}

func TestSegHTML(t *testing.T) {
	got := string(segHTML("7", "12", 3))
	if !strings.Contains(got, `>!12<`) || !strings.Contains(got, `>888<`) {
		t.Errorf("seg padding: %s", got)
	}
	_ = http.StatusOK
}
