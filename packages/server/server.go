package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/public"
)

const COOKIE_EXPIRATION_TIME = time.Hour * 25 * 365

func handleAuth(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == config.GlobalConfig.AuthKey {
		cookie := &http.Cookie{
			Name:    "Token",
			Value:   config.GlobalConfig.AccessToken,
			Secure:  true,
			Expires: time.Now().Add(COOKIE_EXPIRATION_TIME),
		}
		w.Header().Add("Set-Cookie", cookie.String())
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
}

func bgClassForState(state OnlineState) string {
	switch state {
	case StateBootingWaitingForPing, StateBootingWaitingForMc:
		return "bg-yellow"
	case StateOffline, StateBootFailed, StateMcFailed:
		return "bg-red"
	case StateOnline:
		return "bg-green"
	}

	panic(fmt.Sprintf("unexpected server.OnlineState: %#v", state))
}

func formatDuration(timeOfLastChange time.Time) string {
	duration := time.Since(timeOfLastChange)

	if duration < time.Minute {
		return fmt.Sprintf("%ds", int32(duration.Seconds()))
	} else if duration < time.Hour {
		return fmt.Sprintf("%dm", int32(duration.Minutes()))
	} else {
		return fmt.Sprintf("%dh", int32(duration.Hours()))
	}
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	state := GetServerState()

	err := GetTemplate().Execute(w, TemplateArgs{
		StatusBgClass:       bgClassForState(state.State),
		State:               state.State,
		Players:             state.Players,
		TimeSinceLastChange: formatDuration(state.Since),
	})

	if err != nil {
		LogErr("Template execution failed: %s", err)
	}
}

func handleWake(w http.ResponseWriter, r *http.Request) {
	state := RequestWake()

	err := GetTemplate().Execute(w, TemplateArgs{
		StatusBgClass:       bgClassForState(state.State),
		State:               state.State,
		Players:             state.Players,
		TimeSinceLastChange: formatDuration(state.Since),
	})

	if err != nil {
		LogErr("Template execution failed: %s", err)
	}
}

func Run() {
	StartMonitoringGoroutine()

	http.Handle("GET /auth", loggingMiddleware(http.HandlerFunc(handleAuth)))

	http.Handle("GET /{$}", allMiddleware(http.HandlerFunc(handleHome)))
	http.Handle("POST /wake", allMiddleware(http.HandlerFunc(handleWake)))

	fileServer := http.FileServerFS(public.PublicFS)
	if *config.FlagDebug {
		fileServer = http.FileServer(http.Dir("./public"))
	}
	http.Handle("GET /static/", allMiddleware(http.StripPrefix("/static/", fileServer)))

	Log("Listening on http://%s", config.GlobalConfig.ListenAddress)
	Log("Auth at http://%s/auth?key=%s", config.GlobalConfig.ListenAddress, config.GlobalConfig.AuthKey)
	http.ListenAndServe(config.GlobalConfig.ListenAddress, nil)
}
