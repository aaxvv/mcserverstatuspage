package server

import (
	"log"
	"net/http"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
)

func handleHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello"))
}

func Run(conf config.Config) {
	http.HandleFunc("GET /{$}", handleHome)

	log.Printf("Listening on %s", conf.ListenAddress)
	http.ListenAndServe(conf.ListenAddress, nil)
}
