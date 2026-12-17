package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPanelRoutes(t *testing.T) {
	router := NewHandler(nil)
	for _, test := range []struct {
		method, path string
		status       int
		contains     string
	}{
		{"GET", "/", http.StatusOK, "<title>Beshence Bank Admin</title>"},
		{"GET", "/panel.js", http.StatusOK, "/registration"},
		{"GET", "/registration", http.StatusUnauthorized, "unauthorized"},
		{"HEAD", "/registration", http.StatusUnauthorized, ""},
		{"PUT", "/registration", http.StatusUnauthorized, "unauthorized"},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			res := httptest.NewRecorder()
			router.ServeHTTP(res, httptest.NewRequest(test.method, test.path, nil))
			if res.Code != test.status || !strings.Contains(res.Body.String(), test.contains) {
				t.Fatalf("unexpected response: %d %q", res.Code, res.Body.String())
			}
			if res.Header().Get("Cache-Control") != "no-store" ||
				res.Header().Get("Content-Security-Policy") == "" ||
				res.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("missing security headers: %v", res.Header())
			}
			if test.status == http.StatusUnauthorized && !strings.HasPrefix(res.Header().Get("WWW-Authenticate"), "Basic ") {
				t.Error("missing Basic authentication challenge")
			}
		})
	}
}
