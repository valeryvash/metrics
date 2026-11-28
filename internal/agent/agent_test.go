package agent_test

import "github.com/valeryvash/metrics/internal/agent"

var _ agent.Collector = (*agent.CollectorService)(nil)
var _ agent.Sender = (*agent.SenderService)(nil)
