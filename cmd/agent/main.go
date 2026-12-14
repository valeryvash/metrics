package main

import (
	"log"
	"os"

	"github.com/valeryvash/metrics/internal/agent"
	"github.com/valeryvash/metrics/internal/config"
)

func main() {
	aConfig, err := config.LoadAgentConfig(os.Args[1:], os.Environ())
	if err != nil {
		log.Fatal(err)
	}

	collector := agent.NewCollectorService(aConfig.CollectorConfig)
	sender := agent.NewSenderService(aConfig.SenderConfig)

	agnt := agent.NewAgent(collector, sender, aConfig)

	agnt.Run()
}
