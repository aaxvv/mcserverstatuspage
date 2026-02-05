package server

import (
	"log"
	"net/http"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/public"
)

func handleHome(w http.ResponseWriter, r *http.Request) {
	templ := GetTemplate()
	templ.Execute(w, "Hello")
}

func Run(conf config.Config) {
	http.HandleFunc("GET /{$}", handleHome)
	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(public.PublicFS)))

	log.Printf("Listening on %s", conf.ListenAddress)
	http.ListenAndServe(conf.ListenAddress, nil)
}
