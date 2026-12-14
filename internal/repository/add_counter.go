package repository

import models "github.com/valeryvash/metrics/internal/model"

func (m *MemStorage) AddCounter(c models.Metrics) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := getMetricKeyFromMetrics(c)
	v, ok := m.storage[name]
	if ok {
		*v.Delta += *c.Delta
		m.storage[name] = v
	} else {
		m.storage[name] = c
	}

	return nil
}
