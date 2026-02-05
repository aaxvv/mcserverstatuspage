package server

import (
	"log"
	"net/http"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/public"
)

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("Token")
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if cookie.Value != config.GlobalConfig.AccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handleAuth(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == config.GlobalConfig.AuthKey {
		cookie := &http.Cookie{
			Name:   "Token",
			Value:  config.GlobalConfig.AccessToken,
			Secure: true,
		}
		w.Header().Add("Set-Cookie", cookie.String())
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	templ := GetTemplate()
	templ.Execute(w, "Hello")
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	log.Printf("Cookies: %v", r.Header.Get("Cookie"))
}

func Run() {
	http.HandleFunc("GET /auth", handleAuth)

	http.Handle("GET /{$}", authMiddleware(http.HandlerFunc(handleHome)))
	http.Handle("GET /status", authMiddleware(http.HandlerFunc(handleStatus)))
	http.Handle("GET /static/", authMiddleware(http.StripPrefix("/static/", http.FileServerFS(public.PublicFS))))

	log.Printf("Listening on %s", config.GlobalConfig.ListenAddress)
	log.Printf("Auth at http://%s/auth?key=%s", config.GlobalConfig.ListenAddress, config.GlobalConfig.AuthKey)
	http.ListenAndServe(config.GlobalConfig.ListenAddress, nil)
}
