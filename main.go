package main

import "flag"

var FlagDebug = flag.Bool("debug", false, "Enable debug mode")

func Main() {
	flag.Parse()
}
