package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valeryvash/metrics/internal/config"
)

func TestServerConfig(t *testing.T) {
	testCases := []struct {
		name       string
		args       []string
		wantError  bool
		wantConfig config.ServerConfig
	}{
		{
			name: "no commandline args, got default values",
			args: []string{},
			wantConfig: config.ServerConfig{
				BindAddress: "localhost:8080",
			},
		},
		{
			name: "provide known args, got not default values",
			args: []string{
				"-a", "localhost:9091",
			},
			wantConfig: config.ServerConfig{
				BindAddress: "localhost:9091",
			},
		},
		{
			name: "provide unknown args, got error",
			args: []string{
				"-alollo",
			},
			wantError:  true,
			wantConfig: config.ServerConfig{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotConfig, err := config.NewServerConfig(tc.args)

			if tc.wantError {
				require.Error(t, err)
				return
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t,
				tc.wantConfig.BindAddress, gotConfig.BindAddress)
		})
	}
}

func TestAgentConfig(t *testing.T) {
	testCases := []struct {
		name       string
		args       []string
		wantError  bool
		wantConfig config.AgentConfig
	}{
		{
			name: "no commandline args, got default values",
			args: []string{},
			wantConfig: config.AgentConfig{
				SenderConfig:    config.SenderConfig{"localhost:8080"},
				ReportInterval:  10 * time.Second,
				CollectorConfig: config.CollectorConfig{PollInterval: 2 * time.Second},
			},
		},
		{
			name: "provide known args, got not default values",
			args: []string{
				"-a", "localhost:9091",
				"-r", "5",
				"-p", "15",
			},
			wantConfig: config.AgentConfig{
				SenderConfig:    config.SenderConfig{"localhost:9091"},
				ReportInterval:  5 * time.Second,
				CollectorConfig: config.CollectorConfig{PollInterval: 15 * time.Second},
			},
		},
		{
			name: "provide unknown args, got error",
			args: []string{
				"-alollo",
			},
			wantError:  true,
			wantConfig: config.AgentConfig{},
		},
		{
			name: "provide known args but out of range, got error",
			args: []string{
				"-a", "localhost:9091",
				"-r", "601",
				"-p", "601",
			},
			wantError:  true,
			wantConfig: config.AgentConfig{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotConfig, err := config.NewAgentConfig(tc.args)

			if tc.wantError {
				require.Error(t, err)
				return
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t,
				tc.wantConfig.ServerAddress, gotConfig.ServerAddress)
			assert.Equal(t,
				tc.wantConfig.ReportInterval, gotConfig.ReportInterval)
			assert.Equal(t,
				tc.wantConfig.PollInterval, gotConfig.PollInterval)
		})
	}
}
