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
	AccessKey     string `json:"access_key"`
	ListenAddress string `json:"listen_address"`
}

var FlagDebug = flag.Bool("debug", false, "Enable debug mode")
var flagConfigName = flag.String("config", "config.json", "Name of configuration json file")

func Load() Config {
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

	return conf
}
