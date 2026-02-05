package server

import (
	"log"
	"net/http"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/public"
)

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

	http.Handle("GET /{$}", allMiddleware(http.HandlerFunc(handleHome)))
	http.Handle("GET /status", allMiddleware(http.HandlerFunc(handleStatus)))
	fileServer := http.FileServerFS(public.PublicFS)
	if *config.FlagDebug {
		fileServer = http.FileServer(http.Dir("./public"))
	}
	http.Handle("GET /static/", allMiddleware(http.StripPrefix("/static/", fileServer)))

	Log("Listening on http://%s", config.GlobalConfig.ListenAddress)
	Log("Auth at http://%s/auth?key=%s", config.GlobalConfig.ListenAddress, config.GlobalConfig.AuthKey)
	http.ListenAndServe(config.GlobalConfig.ListenAddress, nil)
}
