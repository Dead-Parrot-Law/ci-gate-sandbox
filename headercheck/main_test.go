package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeaderCheck(t *testing.T) {
	for _, tc := range []struct {
		name, csp, frame, cookie string
		want                     int
	}{
		{"good", "default-src 'self'; frame-ancestors 'none'", "", "session=fake; HttpOnly; SameSite=Lax", 0},
		{"missing CSP", "", "DENY", "", 1},
		{"weak CSP", "script-src *", "DENY", "", 1},
		{"missing frame protection", "default-src 'self'", "", "", 1},
		{"weak cookie", "default-src 'self'", "DENY", "session=fake", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Security-Policy", tc.csp)
				w.Header().Set("X-Frame-Options", tc.frame)
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.Header().Set("Referrer-Policy", "no-referrer")
				if tc.cookie != "" {
					w.Header().Add("Set-Cookie", tc.cookie)
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			if got := run([]string{server.URL}); got != tc.want {
				t.Fatalf("exit code %d, want %d", got, tc.want)
			}
		})
	}
}
