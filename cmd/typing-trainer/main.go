package main

import (
	"log"

	"github.com/siarheistsiapanau/typing-trainer/internal/ui"
)

// Build metadata, injected via -ldflags by the build-release target.
var (
	Version   = "dev"
	CommitSHA = "unknown"
	BuildTime = "unknown"
)

func main() {
	if err := ui.Run(); err != nil {
		log.Fatalf("typing-trainer exited with error: %v", err)
	}
}
