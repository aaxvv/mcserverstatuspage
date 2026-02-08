package config

import (
	"encoding/json"
	"flag"
	"log"
	"os"
)

type Config struct {
	Server struct {
		Host string `json:"host"`
		Mac  string `json:"mac"`
	} `json:"server"`
	AuthKey       string `json:"auth_key"`
	AccessToken   string `json:"access_token"`
	ListenAddress string `json:"listen_address"`
	BootTimeout   int32  `json:"boot_timeout"`
	McTimeout     int32  `json:"mc_timeout"`
}

var FlagDebug = flag.Bool("debug", false, "Enable debug mode")
var flagConfigName = flag.String("config", "config.json", "Name of configuration json file")

var GlobalConfig Config

func Load() {
	flag.Parse()

	confFile, err := os.ReadFile(*flagConfigName)
	if err != nil {
		log.Fatalf("Failed to load config file: %s", err)
	}

	var conf Config
	err = json.Unmarshal(confFile, &conf)
	if err != nil {
		log.Fatalf("Failed to unmarshal config file: %s", err)
	}

	GlobalConfig = conf
}
