package service

import (
	models "github.com/valeryvash/metrics/internal/model"
)

//go:generate mockery --name=Repository --output=mocks --outpkg=mocks
type Repository interface {
	ReplaceGauge(models.Metrics) error
	AddCounter(models.Metrics) error
	GetMetricByTypeAndName(mType, name string) (models.Metrics, error)
	GetAll() ([]models.Metrics, error)
}

type Service struct {
	r Repository
}

func NewService(r Repository) *Service {
	return &Service{
		r: r,
	}
}
