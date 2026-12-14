package main

import (
	"log"

	initiator "github.com/alok-pandit/scratchpad/src"
)

// version is set at build time: -ldflags "-X main.version=..."
var version = "dev"

func main() {
	log.Printf("scratchpad %s starting", version)
	initiator.Initialize()
}
