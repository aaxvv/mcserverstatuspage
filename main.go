package main

import (
	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/packages/server"
)

func main() {
	config := config.Load()

	server.Run(config)
}
