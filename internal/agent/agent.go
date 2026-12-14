package agent

import (
	//nolint: depguard // TODO: replace after adding logger to the app
	"log"
	"time"

	"github.com/valeryvash/metrics/internal/config"
	models "github.com/valeryvash/metrics/internal/model"
)

//go:generate mockery --name=Collector --output=mocks --outpkg=mocks
type Collector interface {
	GrabMetrics() []models.Metrics
	ResetDeltas()
	RunUpdate()
}

//go:generate mockery --name=Sender --output=mocks --outpkg=mocks
type Sender interface {
	SendMetrics([]models.Metrics) error
}

type Agent struct {
	c              Collector
	s              Sender
	reportInterval time.Duration
}

func NewAgent(c Collector, s Sender, config config.AgentConfig) *Agent {
	return &Agent{
		c:              c,
		s:              s,
		reportInterval: config.ReportInterval,
	}
}

func (a *Agent) SendMetrics() error {
	if err := a.s.SendMetrics(a.c.GrabMetrics()); err != nil {
		return err
	}
	a.c.ResetDeltas()
	return nil
}

func (a *Agent) Run() {
	a.c.RunUpdate()

	for {
		if err := a.SendMetrics(); err != nil {
			log.Printf("send metrics error: %s", err)
		}
		time.Sleep(a.reportInterval)
	}
}
