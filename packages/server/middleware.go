package server

import (
	"net/http"
	"time"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/fatih/color"
)

func getRemoteAddr(r *http.Request) string {
	proxiedClient := r.Header.Get("X-Forwarded-For")
	if proxiedClient != "" {
		return proxiedClient
	}

	return r.RemoteAddr
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("Token")
		if err != nil || cookie.Value != config.GlobalConfig.AccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("401 Not Authorized\n\nAn access key is required to use this service.\nIf you were previously authenticated, your cookie may have expired."))
			Log("%s \"%s\": %s", color.GreenString(r.Method), r.RequestURI, color.RedString("Rejected unauthorized request from %s", getRemoteAddr(r)))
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

		Log("%s \"%s\" from %s (%d µs)", color.GreenString(r.Method), r.RequestURI, getRemoteAddr(r), timeTaken.Microseconds())
	})
}

func allMiddleware(next http.Handler) http.Handler {
	return authMiddleware(loggingMiddleware(next))
}
