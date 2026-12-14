package repository

import models "github.com/valeryvash/metrics/internal/model"

func (m *MemStorage) GetAll() ([]models.Metrics, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	resp := make([]models.Metrics, 0, len(m.storage))
	for _, v := range m.storage {
		resp = append(resp, v)
	}

	return resp, nil
}
