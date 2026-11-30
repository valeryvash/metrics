package repository

import (
	"fmt"
	"sync"

	models "github.com/valeryvash/metrics/internal/model"
)

type MemStorage struct {
	mu      sync.Mutex
	storage map[models.MetricName]models.Metrics
}

func NewMemStorage() *MemStorage {
	return &MemStorage{storage: make(map[models.MetricName]models.Metrics, 0)}
}

func (m *MemStorage) UpsertGauge(g models.Metrics) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := g.ToMetricName()
	v, ok := m.storage[name]
	if ok {
		v.Value = g.Value
		m.storage[name] = v
	} else {
		m.storage[name] = g
	}

	return nil
}

func (m *MemStorage) AddCounter(c models.Metrics) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := c.ToMetricName()
	v, ok := m.storage[name]
	if ok {
		*v.Delta += *c.Delta
		m.storage[name] = v
	} else {
		m.storage[name] = c
	}

	return nil
}

func (m *MemStorage) GetMetricByName(mName models.MetricName) (models.Metrics, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	resp, ok := m.storage[mName]
	if !ok {
		return models.Metrics{}, fmt.Errorf("%w (name/type): %s/%s", models.ErrMetricNotFoundByName, mName.Name, mName.Type)
	}

	return resp, nil
}

func (m *MemStorage) GetAll() ([]models.Metrics, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	resp := make([]models.Metrics, 0, len(m.storage))
	for _, v := range m.storage{
		resp = append(resp, v)
	}

	return resp, nil
}
