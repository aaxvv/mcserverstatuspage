package main

import (
	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/packages/server"
)

func main() {
	config.Load()
	server.Run()
}
