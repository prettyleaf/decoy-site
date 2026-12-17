package main

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The mirror's package-manager endpoints. Every one of them needs a token,
// so they answer the way each protocol's clients expect a refusal: the OCI
// distribution error document, npm's JSON error, pip's and Go's plain text.

func isRegistryPath(p string) bool {
	return p == "/v2" || strings.HasPrefix(p, "/v2/") ||
		p == "/npm" || strings.HasPrefix(p, "/npm/") ||
		p == "/pypi" || strings.HasPrefix(p, "/pypi/") ||
		p == "/go" || strings.HasPrefix(p, "/go/")
}

func (s *Server) registry(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	w.Header().Set("Cache-Control", "no-store")
	switch {
	case p == "/v2" || strings.HasPrefix(p, "/v2/"):
		s.oci(w, r)
	case p == "/npm" || strings.HasPrefix(p, "/npm/"):
		s.npm(w, r)
	case p == "/pypi" || strings.HasPrefix(p, "/pypi/"):
		s.pypi(w, r)
	default:
		s.goproxy(w, r)
	}
}

// credentialsOffered reports whether the request carries any credentials;
// they are never valid, but a client that sent some waits as long as a real
// lookup would before it hears so.
func credentialsOffered(r *http.Request) bool {
	if r.Header.Get("Authorization") != "" {
		pause(60*time.Millisecond, 180*time.Millisecond)
		return true
	}
	return false
}

// ---------------------------------------------------------------- OCI (/v2/)

var ociRepoPath = regexp.MustCompile(`^/v2/(.+)/(manifests|blobs|tags)/`)

func (s *Server) oci(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Docker-Distribution-Api-Version", "registry/2.0")
	host := s.cfg.value("HOST")

	if r.URL.Path == "/v2/token" {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			h.Set("Allow", "GET, POST")
			ociError(w, http.StatusMethodNotAllowed, "UNSUPPORTED", "The operation is unsupported.")
			return
		}
		if _, _, ok := r.BasicAuth(); ok {
			pause(250*time.Millisecond, 700*time.Millisecond)
			h.Set("WWW-Authenticate", fmt.Sprintf(`Basic realm="%s"`, host))
			ociError(w, http.StatusUnauthorized, "UNAUTHORIZED", "incorrect username or password")
			return
		}
		h.Set("WWW-Authenticate", fmt.Sprintf(`Basic realm="%s"`, host))
		ociError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	challenge := fmt.Sprintf(`Bearer realm="https://%s/v2/token",service="%s"`, host, host)
	if m := ociRepoPath.FindStringSubmatch(r.URL.Path); m != nil {
		action := "pull"
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			action = "pull,push"
		}
		challenge += fmt.Sprintf(`,scope="repository:%s:%s"`, m[1], action)
	}
	if credentialsOffered(r) {
		challenge += `,error="invalid_token"`
	}
	h.Set("WWW-Authenticate", challenge)
	if r.Method == http.MethodHead {
		h.Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	ociError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
}

func ociError(w http.ResponseWriter, status int, code, msg string) {
	body := fmt.Sprintf(`{"errors":[{"code":%q,"message":%q,"detail":null}]}`+"\n", code, msg)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	fmt.Fprint(w, body)
}

// ---------------------------------------------------------------- npm

func (s *Server) npm(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p == "/npm" {
		http.Redirect(w, r, "/npm/", http.StatusMovedPermanently)
		return
	}
	// npm ping answers without a token, like the public registry.
	if p == "/npm/-/ping" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}
	if p == "/npm/-/v1/login" && r.Method == http.MethodPost {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "web login is not enabled; use an access token from the dashboard"})
		return
	}
	credentialsOffered(r)
	w.Header().Set("WWW-Authenticate", `Bearer realm="npm"`)
	writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required to access this registry"})
}

// ---------------------------------------------------------------- PyPI

func (s *Server) pypi(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p == "/pypi" || p == "/pypi/" {
		http.Redirect(w, r, "/pypi/simple/", http.StatusMovedPermanently)
		return
	}
	credentialsOffered(r)
	w.Header().Set("WWW-Authenticate", `Basic realm="pypi"`)
	plain(w, http.StatusUnauthorized, "401 Unauthorized: credentials are required for this index.\n")
}

// ---------------------------------------------------------------- Go

func (s *Server) goproxy(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/go" {
		http.Redirect(w, r, "/go/", http.StatusMovedPermanently)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		plain(w, http.StatusMethodNotAllowed, "method not allowed\n")
		return
	}
	credentialsOffered(r)
	w.Header().Set("WWW-Authenticate", `Basic realm="go"`)
	plain(w, http.StatusUnauthorized, "unauthorized: set GOAUTH or ~/.netrc credentials for this proxy\n")
}

func plain(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	fmt.Fprint(w, body)
}
