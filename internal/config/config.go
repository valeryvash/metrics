package config

import (
	"errors"
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type LoggerConfig struct {
	Level string `env:"LEVEL" envDefault:"INFO"`
}

type ServerConfig struct {
	LoggerConfig `env:"LOGGER"`

	BindAddress       string        `env:"ADDRESS"              envDefault:"localhost:8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_DURATION" envDefault:"5s"`
}

type AgentConfig struct {
	CollectorConfig
	SenderConfig

	ReportInterval time.Duration `env:"REPORT_INTERVAL" envDefault:"10s"`
}

type CollectorConfig struct {
	PollInterval time.Duration `env:"POLL_INTERVAL" envDefault:"2s"`
}

type SenderConfig struct {
	ServerAddress string `env:"ADDRESS" envDefault:"localhost:8080"`
}

func agentFlagToEnv(flag string) (string, bool) {
	envName, ok := map[string]string{
		"a": "ADDRESS",
		"r": "REPORT_INTERVAL",
		"p": "POLL_INTERVAL",
	}[flag]

	return envName, ok
}

func serverFlagToEnv(flag string) (string, bool) {
	envName, ok := map[string]string{
		"a": "ADDRESS",
		"r": "READ_HEADER_DURATION",
		"l": "LOGGING_LEVEL",
	}[flag]

	return envName, ok
}

func LoadServerConfig(args, envs []string) (ServerConfig, error) {
	var (
		sConfig ServerConfig
		err     error

		envsMap map[string]string
	)

	envsMap = env.ToMap(envs)

	fSet := flag.NewFlagSet("server", flag.ContinueOnError)

	fSet.String("a", "", "Bind address for server start")
	fSet.String("r", "", "Read header duration for server")
	fSet.String("l", "", "Logging level")

	err = fSet.Parse(args)
	if err != nil {
		return sConfig, fmt.Errorf("failed to parse server config: %w", err)
	}

	var errClosure error
	fSet.Visit(func(f *flag.Flag) {
		envName, ok := serverFlagToEnv(f.Name)
		if !ok {
			errClosure = fmt.Errorf("passed flag name %s not found", f.Name)
			return
		}

		_, ok = envsMap[envName]
		if !ok {
			envsMap[envName] = f.Value.String()
		}
	})
	if errClosure != nil {
		return sConfig, errClosure
	}

	for k, v := range envsMap {
		if k == "READ_HEADER_DURATION" {
			if _, errParse := time.ParseDuration(v); errParse != nil {
				envsMap[k] = v + "s"
			}
		}
	}

	err = env.ParseWithOptions(&sConfig, env.Options{
		Environment: envsMap,
	})
	if err != nil {
		return sConfig, fmt.Errorf("failed to parse envs: %w", err)
	}

	return sConfig, nil
}

func LoadAgentConfig(args, envs []string) (AgentConfig, error) {
	var (
		aConfig AgentConfig
		err     error

		envsMap map[string]string
	)

	envsMap = env.ToMap(envs)

	fSet := flag.NewFlagSet("agent", flag.ContinueOnError)

	fSet.String("a", "", "Address for server metrics update")
	fSet.String("r", "", "reportInterval: period for metrics send")
	fSet.String("p", "", "pollInterval: period for metrics update")

	err = fSet.Parse(args)
	if err != nil {
		return aConfig, fmt.Errorf("failed to parse agent config: %w", err)
	}

	var errClosure error
	fSet.Visit(func(f *flag.Flag) {
		envName, ok := agentFlagToEnv(f.Name)
		if !ok {
			errClosure = fmt.Errorf("passed flag name %s not found", f.Name)
			return
		}

		_, ok = envsMap[envName]
		if !ok {
			envsMap[envName] = f.Value.String()
		}
	})
	if errClosure != nil {
		return aConfig, errClosure
	}

	for k, v := range envsMap {
		if k == "REPORT_INTERVAL" || k == "POLL_INTERVAL" {
			if _, errParse := time.ParseDuration(v); errParse != nil {
				envsMap[k] = v + "s"
			}
		}
	}

	err = env.ParseWithOptions(&aConfig, env.Options{
		Environment: envsMap,
	})
	if err != nil {
		return aConfig, fmt.Errorf("failed to parse envs: %w", err)
	}

	err = aConfig.Validate()
	if err != nil {
		return aConfig, fmt.Errorf("failed to validate agent config: %w", err)
	}

	return aConfig, nil
}

func (a AgentConfig) Validate() error {
	var err error
	if a.PollInterval > 10*time.Minute || a.PollInterval < 1*time.Second {
		err = errors.Join(
			err,
			fmt.Errorf("poll interval out of range (1 sec:10min): %s", a.PollInterval),
		)
	}
	if a.ReportInterval > 10*time.Minute || a.ReportInterval < 1*time.Second {
		err = errors.Join(
			err,
			fmt.Errorf("report interval out of range (1 sec:10min): %s", a.ReportInterval),
		)
	}

	return err
}
