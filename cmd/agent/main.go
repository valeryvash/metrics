package main

import (
	"time"

	"github.com/valeryvash/metrics/internal/agent"
)

func main() {
	var (
		pollInterval   = 2 * time.Second
		reportInterval = 10 * time.Second
		serverAddr     = "localhost:8080"
	)

	collector := agent.NewCollectorService(pollInterval)
	sender := agent.NewSenderService(serverAddr)

	agent := agent.NewAgent(collector, sender, reportInterval)

	agent.Run()
}
