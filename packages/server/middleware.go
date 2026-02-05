package server

import (
	"net/http"
	"time"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/fatih/color"
)

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("Token")
		if err != nil || cookie.Value != config.GlobalConfig.AccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			Log("%s %s: %s", color.GreenString(r.Method), r.RequestURI, color.RedString("Rejected unauthorized request"))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		next.ServeHTTP(w, r)
		timeTaken := time.Since(startTime)

		Log("%s %s (%d µs)", color.GreenString(r.Method), r.RequestURI, timeTaken.Microseconds())
	})
}

func allMiddleware(next http.Handler) http.Handler {
	return authMiddleware(loggingMiddleware(next))
}
