package main

import (
	"net/http"
	"strings"
)

// stripPathPrefix lets the API answer both with and without a path prefix.
//
// Tailscale Funnel strips "/api" before a request gets here, so the app's
// https://homeserver.../api/matches arrives as /matches. A Cloudflare Tunnel
// (api.riftfit.win) can route by path but can't strip it, so the same request
// arrives as /api/matches. This removes the prefix when it's there so both
// front doors reach the same routes.
func stripPathPrefix(prefix string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			r2 := r.Clone(r.Context())
			r2.URL.Path = strings.TrimPrefix(p, prefix)
			if r2.URL.Path == "" {
				r2.URL.Path = "/"
			}
			r2.URL.RawPath = ""
			r = r2
		}
		next.ServeHTTP(w, r)
	})
}
