package config

import (
	"errors"
	"flag"
	"fmt"
	"time"
)

type ServerConfig struct {
	BindAddress string
}

type AgentConfig struct {
	ServerAddress  string
	ReportInterval time.Duration
	PollInterval   time.Duration
}

func NewServerConfig(args []string) (ServerConfig, error) {
	var sConfig ServerConfig

	set := flag.NewFlagSet("server", flag.ContinueOnError)

	set.StringVar(&sConfig.BindAddress, "a", "localhost:8080", "Bind address for server start")

	err := set.Parse(args)
	if err != nil {
		return sConfig, fmt.Errorf("failed to parse server config: %w", err)
	}

	return sConfig, nil
}

func NewAgentConfig(args []string) (aConfig AgentConfig, err error) {
	set := flag.NewFlagSet("agent", flag.ContinueOnError)

	set.StringVar(&aConfig.ServerAddress, "a", "localhost:8080", "Address for server metrics update")
	set.DurationVar(&aConfig.ReportInterval, "r", 10*time.Second, "reportInterval: period for metrics send")
	set.DurationVar(&aConfig.PollInterval, "p", 2*time.Second, "pollInterval: period for metrics update")

	err = set.Parse(args)
	if err != nil {
		return aConfig, fmt.Errorf("failed to parse agent config: %w", err)
	}

	err = aConfig.Validate()
	if err != nil {
		return aConfig, fmt.Errorf("failed to validate agent config: %w", err)
	}

	return aConfig, nil
}

func (a AgentConfig) Validate() (err error) {
	if a.PollInterval > 10*time.Minute || a.PollInterval < 1*time.Second {
		err = errors.Join(err, fmt.Errorf("poll interval out of range (1 sec:10min): %d", a.PollInterval))
	}
	if a.ReportInterval > 10*time.Minute || a.ReportInterval < 1*time.Second {
		err = errors.Join(err, fmt.Errorf("report interval out of range (1 sec:10min): %d", a.PollInterval))
	}

	return err
}
