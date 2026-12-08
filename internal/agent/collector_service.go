package agent

import (
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"github.com/valeryvash/metrics/internal/config"
	models "github.com/valeryvash/metrics/internal/model"
)

type CollectorService struct {
	state        []models.Metrics
	mu           sync.Mutex
	pollCount    int64
	pollInterval time.Duration
}

func NewCollectorService(config config.CollectorConfig) *CollectorService {
	return &CollectorService{pollCount: 0, pollInterval: config.PollInterval}
}

func (s *CollectorService) getPollCountAndIncrease() int64 {
	s.pollCount++
	return s.pollCount - 1
}

func (s *CollectorService) RunUpdate() {
	s.UpdateState()
	go func() {
		for {
			time.Sleep(s.pollInterval)
			s.UpdateState()
		}
	}()
}

func (s *CollectorService) GrabMetrics() []models.Metrics {
	s.mu.Lock()
	defer s.mu.Unlock()

	m := make([]models.Metrics, len(s.state))
	copy(m, s.state)

	return m
}

func (s *CollectorService) ResetDeltas() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pollCount = 0
}

func (s *CollectorService) UpdateState() {
	var m runtime.MemStats
	ms := make([]models.Metrics, 0)

	runtime.ReadMemStats(&m)

	ms = append(ms, models.NewGauge("Alloc", float64(m.Alloc)))
	ms = append(ms, models.NewGauge("BuckHashSys", float64(m.BuckHashSys)))
	ms = append(ms, models.NewGauge("Frees", float64(m.Frees)))
	ms = append(ms, models.NewGauge("GCCPUFraction", m.GCCPUFraction))
	ms = append(ms, models.NewGauge("GCSys", float64(m.GCSys)))
	ms = append(ms, models.NewGauge("HeapAlloc", float64(m.HeapAlloc)))
	ms = append(ms, models.NewGauge("HeapIdle", float64(m.HeapIdle)))
	ms = append(ms, models.NewGauge("HeapInuse", float64(m.HeapInuse)))
	ms = append(ms, models.NewGauge("HeapObjects", float64(m.HeapObjects)))
	ms = append(ms, models.NewGauge("HeapReleased", float64(m.HeapReleased)))
	ms = append(ms, models.NewGauge("HeapSys", float64(m.HeapSys)))
	ms = append(ms, models.NewGauge("LastGC", float64(m.LastGC)))
	ms = append(ms, models.NewGauge("Lookups", float64(m.Lookups)))
	ms = append(ms, models.NewGauge("MCacheInuse", float64(m.MCacheInuse)))
	ms = append(ms, models.NewGauge("MCacheSys", float64(m.MCacheSys)))
	ms = append(ms, models.NewGauge("MSpanInuse", float64(m.MSpanInuse)))
	ms = append(ms, models.NewGauge("MSpanSys", float64(m.MSpanSys)))
	ms = append(ms, models.NewGauge("Mallocs", float64(m.Mallocs)))
	ms = append(ms, models.NewGauge("NextGC", float64(m.NextGC)))
	ms = append(ms, models.NewGauge("NumForcedGC", float64(m.NumForcedGC)))
	ms = append(ms, models.NewGauge("NumGC", float64(m.NumGC)))
	ms = append(ms, models.NewGauge("OtherSys", float64(m.OtherSys)))
	ms = append(ms, models.NewGauge("PauseTotalNs", float64(m.PauseTotalNs)))
	ms = append(ms, models.NewGauge("StackInuse", float64(m.StackInuse)))
	ms = append(ms, models.NewGauge("StackSys", float64(m.StackSys)))
	ms = append(ms, models.NewGauge("Sys", float64(m.Sys)))
	ms = append(ms, models.NewGauge("TotalAlloc", float64(m.TotalAlloc)))

	ms = append(ms, models.NewCounter("PollCount", s.getPollCountAndIncrease()))
	//nolint:gosec // Учебное приложение. сrypto/rand не критичен здесь
	ms = append(ms, models.NewGauge("RandomValue", rand.Float64()))

	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = ms
}
