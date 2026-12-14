package repository

import (
	"fmt"

	models "github.com/valeryvash/metrics/internal/model"
)

func (m *MemStorage) GetMetricByTypeAndName(mType, name string) (models.Metrics, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	resp, ok := m.storage[newMetricKey(mType, name)]
	if !ok {
		return models.Metrics{}, fmt.Errorf("%w (name/type): %s/%s", models.ErrMetricNotFoundByName, name, mType)
	}

	return resp, nil
}
