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
			"BRAND": "Testbrand", "HOST": "mirror.test", "REGION": "eu-test-1",
			"CITY": "Testcity", "EMAIL": "hi@mirror.test", "COMPANY": "Test Ltd",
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
		{"GET", "/healthz", 404},
		{"GET", "/robots.txt", 200},
		{"GET", "/.well-known/security.txt", 200},
		{"GET", "/favicon.ico", 200},
		{"GET", "/api/v1/health", 200},
		{"GET", "/api/v1/region", 200},
		{"GET", "/api/v1/status", 200},
		{"GET", "/api/v1/unknown", 404},
		{"GET", "/api/v1/tokens", 401},
		{"PUT", "/api/v1/tokens", 405},
		{"OPTIONS", "/api/v1/pins", 204},
		{"GET", "/v2/", 401},
		{"GET", "/v2/library/alpine/manifests/3.20", 401},
		{"GET", "/v2/token", 401},
		{"GET", "/npm/-/ping", 200},
		{"GET", "/npm/react", 401},
		{"GET", "/pypi/", 301},
		{"GET", "/pypi/simple/requests/", 401},
		{"GET", "/go/golang.org/x/sys/@v/list", 401},
		{"POST", "/go/x", 405},
	}
	for _, c := range cases {
		if w := do(s, c.method, c.path, nil, nil); w.Code != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, w.Code, c.want)
		}
	}
}

func TestAPIAuth(t *testing.T) {
	s := testServer(t)
	type apiErr struct {
		Errors []struct{ Status, Code string } `json:"errors"`
	}
	w := do(s, "GET", "/api/v1/tokens", nil, nil)
	if w.Header().Get("WWW-Authenticate") != `Bearer realm="api"` {
		t.Errorf("WWW-Authenticate: %q", w.Header().Get("WWW-Authenticate"))
	}
	var body apiErr
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body.Errors) != 1 || body.Errors[0].Code != "unauthenticated" || body.Errors[0].Status != "401" {
		t.Errorf("body %+v", body)
	}
	w = do(s, "GET", "/api/v1/tokens", nil, map[string]string{"Authorization": "Bearer nope"})
	body = apiErr{}
	json.Unmarshal(w.Body.Bytes(), &body)
	if w.Code != 401 || body.Errors[0].Code != "invalid_token" {
		t.Errorf("malformed token: %d %+v", w.Code, body)
	}
}

func TestRegistryProtocols(t *testing.T) {
	s := testServer(t)
	w := do(s, "GET", "/v2/library/alpine/manifests/3.20", nil, nil)
	if w.Header().Get("Docker-Distribution-Api-Version") != "registry/2.0" {
		t.Error("missing Docker-Distribution-Api-Version")
	}
	want := `Bearer realm="https://mirror.test/v2/token",service="mirror.test",scope="repository:library/alpine:pull"`
	if got := w.Header().Get("WWW-Authenticate"); got != want {
		t.Errorf("oci challenge %q", got)
	}
	if !strings.Contains(w.Body.String(), `"code":"UNAUTHORIZED"`) {
		t.Errorf("oci body %s", w.Body.String())
	}
	if w := do(s, "GET", "/pypi/simple/", nil, nil); w.Header().Get("WWW-Authenticate") != `Basic realm="pypi"` {
		t.Error("pypi challenge")
	}
}

func TestLoginNeverSucceeds(t *testing.T) {
	s := testServer(t)
	w := do(s, "GET", "/login", nil, nil)
	cookie := w.Result().Cookies()[0]
	tok := regexp.MustCompile(`name="_xsrf" value="([0-9a-f]{64})"`).FindStringSubmatch(w.Body.String())[1]

	form := url.Values{"_xsrf": {tok}, "email": {"a@example.com"}, "password": {"hunter2"}}
	r := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	if rec.Code != 401 || !strings.Contains(rec.Body.String(), "The email or password is incorrect.") {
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
	if s.RPS(at) != s.RPS(at) || s.Objects(0, at) != s.Objects(0, at) {
		t.Fatal("synth not deterministic")
	}
	if s.Objects(0, at.Add(24*time.Hour)) <= s.Objects(0, at) {
		t.Error("objects should grow")
	}
	for _, inc := range s.Incidents(at) {
		if !inc.Resolved.Before(at) {
			t.Errorf("incident %s still running", inc.ID)
		}
	}
}

func TestNoMainBranchAssets(t *testing.T) {
	s := testServer(t)
	for p := range s.static {
		if strings.Contains(p, "dseg") || strings.Contains(p, "jetbrains") || strings.Contains(p, "barlow") {
			t.Errorf("asset from the main variant: %s", p)
		}
	}
	_ = http.StatusOK
}
