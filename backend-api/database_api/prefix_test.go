package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStripPathPrefix(t *testing.T) {
	var got string
	h := stripPathPrefix("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Path
	}))
	cases := map[string]string{
		"/api/matches":       "/matches",
		"/matches":           "/matches",
		"/api":               "/",
		"/api/web/profile/x": "/web/profile/x",
		"/apiary":            "/apiary",
	}
	for in, want := range cases {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", in, nil))
		if got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}
