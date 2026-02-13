package server

import (
	"fmt"
	"sync"
	"time"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/packages/mcserver"
	"github.com/aaxvv/mcserverstatuspage/packages/remotesystem"
)

const (
	QueryRateIdle    = time.Second * 20
	QueryRateBooting = time.Second * 3
)

type OnlineState int32

const (
	StateOffline OnlineState = iota
	StateBootingWaitingForPing
	StateBootingWaitingForMc
	StateOnline
	StateBootFailed
	StateMcFailed
)

func (s OnlineState) String() string {
	switch s {
	case StateBootingWaitingForPing:
		return "System Booting"
	case StateBootingWaitingForMc:
		return "Minecraft Server Starting"
	case StateOffline:
		return "Server Offline"
	case StateOnline:
		return "Server Online"
	case StateBootFailed:
		return "System Failed to Boot"
	case StateMcFailed:
		return "Minecraft Server Failed to Start"
	default:
		panic(fmt.Sprintf("unexpected server.OnlineState: %#v", s))
	}
}

func (s OnlineState) IsFailed() bool {
	return s == StateBootFailed || s == StateMcFailed
}

func (s OnlineState) IsBooting() bool {
	return s == StateBootingWaitingForPing || s == StateBootingWaitingForMc
}

func (s OnlineState) IsOffline() bool {
	return s == StateOffline || s == StateBootingWaitingForPing
}

type ServerState struct {
	State   OnlineState
	Since   time.Time
	Players []string
}

var wakeChan = make(chan chan ServerState)
var stateMutex = sync.Mutex{}
var state = ServerState{
	State:   StateOffline,
	Since:   time.Now(),
	Players: []string{},
}

func updateState(newState ServerState, overrideFailure bool) {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	if state.State.IsFailed() && !overrideFailure {
		return
	}

	if state.State != newState.State {
		state.Since = time.Now()
		state.State = newState.State
	}

	state.Players = newState.Players
}

func GetServerState() ServerState {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	return state
}

// this giant branching control flow is kind of ugly but it works for now
func monitoringGoroutine() {
	for {
		currState := GetServerState()
		LogDebug("Current server state: %s", currState.State.String())

		var waitChan <-chan time.Time
		if currState.State.IsBooting() {
			waitChan = time.After(QueryRateBooting)
		} else {
			waitChan = time.After(QueryRateIdle)
		}

		select {
		case returnChan := <-wakeChan:
			if currState.State.IsOffline() {
				wakeServer()
			}
			returnChan <- GetServerState()
			continue
		case <-waitChan:
		}

		server := config.GlobalConfig.Server
		up, err := remotesystem.IsUp(remotesystem.System{
			Host: server.Host,
			Mac:  server.Mac,
		})

		if err != nil {
			LogErr("Ping to server failed: %s", err)
		}

		// only do this part if not in booting failed state, otherwise we would
		// always immediately overwrite that state and it would barely show up
		if (err != nil || !up) && (currState.State != StateBootFailed) {
			// server not responding
			if currState.State == StateBootingWaitingForPing {
				// currently waiting for boot
				if time.Since(currState.Since) < (time.Second * time.Duration(config.GlobalConfig.BootTimeout)) {
					LogDebug("Server not up, but still within boot timeout -> staying in booting state")
					updateState(ServerState{
						State: StateBootingWaitingForPing,
					}, false)
				} else {
					LogErr("Server still not booted after exceeding boot_timeout, setting to failed state")
					updateState(ServerState{
						State: StateBootFailed,
					}, false)
				}
			} else {
				LogDebug("Server not up and not within boot timeout -> setting to offline")
				updateState(ServerState{
					State: StateOffline,
				}, true)
			}
			continue
		}

		playerList, err := mcserver.ServerListPing(server.Host, 25565)

		if err != nil {
			// mc server not yet reachable
			if time.Since(currState.Since) < (time.Second * time.Duration(config.GlobalConfig.McTimeout)) {
				LogDebug("Minecraft not up, but still within mc timeout -> staying in booting state")
				updateState(ServerState{
					State: StateBootingWaitingForMc,
				}, false)
			} else {
				// timeout exceeded -> failed state
				LogErr("Minecraft still not available after exceeding mc_timeout, setting to failed state")
				updateState(ServerState{
					State: StateMcFailed,
				}, false)
			}
			continue
		}

		updateState(ServerState{
			State:   StateOnline,
			Players: playerList.Usernames,
		}, true)
	}
}

func StartMonitoringGoroutine() {
	Log("Starting monitoring goroutine")
	go monitoringGoroutine()
}

func RequestWake() ServerState {
	returnChan := make(chan ServerState)
	wakeChan <- returnChan
	return <-returnChan
}

func wakeServer() {
	server := config.GlobalConfig.Server
	Log("Waking system (%s / %s)", server.Host, server.Mac)
	err := remotesystem.Wake(remotesystem.System{
		Host: server.Host,
		Mac:  server.Mac,
	})

	if err != nil {
		LogErr("Failed to send wake packet: %s", err)
		updateState(ServerState{
			State: StateBootFailed,
		}, true)
	} else {
		updateState(ServerState{
			State: StateBootingWaitingForPing,
		}, true)
	}
}
