package repository

import models "github.com/valeryvash/metrics/internal/model"

func (m *MemStorage) ReplaceGauge(g models.Metrics) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := getMetricKeyFromMetrics(g)
	m.storage[name] = g

	return nil
}
