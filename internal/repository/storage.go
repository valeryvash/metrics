package repository

import (
	"sync"

	models "github.com/valeryvash/metrics/internal/model"
)

type MemStorage struct {
	mu      sync.Mutex
	storage map[metricKey]models.Metrics
}

func NewMemStorage() *MemStorage {
	return &MemStorage{storage: make(map[metricKey]models.Metrics, 0)}
}
