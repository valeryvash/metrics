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
	reportInterval string
	ReportInterval time.Duration
	CollectorConfig
	SenderConfig
}

type CollectorConfig struct {
	pollInterval string
	PollInterval time.Duration
}

type SenderConfig struct {
	ServerAddress string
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
	set.StringVar(&aConfig.reportInterval, "r", "10", "reportInterval: period for metrics send")
	set.StringVar(&aConfig.pollInterval, "p", "2", "pollInterval: period for metrics update")

	err = set.Parse(args)
	if err != nil {
		return aConfig, fmt.Errorf("failed to parse agent config: %w", err)
	}

	err = aConfig.ParseStringsToDuration()
	if err != nil {
		return aConfig, fmt.Errorf("failed to parse strings to duration for agent config: %w", err)
	}

	err = aConfig.Validate()
	if err != nil {
		return aConfig, fmt.Errorf("failed to validate agent config: %w", err)
	}

	return aConfig, nil
}

func (a *AgentConfig) ParseStringsToDuration() (err error) {
	temp1, err1 := time.ParseDuration(a.pollInterval + "s")
	if err1 != nil {
		err = errors.Join(err, err1)
	} else {
		a.PollInterval = temp1
	}

	temp2, err2 := time.ParseDuration(a.reportInterval + "s")
	if err2 != nil {
		err = errors.Join(err, err2)
	} else {
		a.ReportInterval = temp2
	}

	return err
}

func (a AgentConfig) Validate() (err error) {
	if a.PollInterval > 10*time.Minute || a.PollInterval < 1*time.Second {
		err = errors.Join(err, fmt.Errorf("poll interval out of range (1 sec:10min): %s", a.PollInterval))
	}
	if a.ReportInterval > 10*time.Minute || a.ReportInterval < 1*time.Second {
		err = errors.Join(err, fmt.Errorf("report interval out of range (1 sec:10min): %s", a.ReportInterval))
	}

	return err
}
