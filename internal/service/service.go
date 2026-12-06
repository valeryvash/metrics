package service

import (
	"fmt"

	models "github.com/valeryvash/metrics/internal/model"
)

//go:generate mockery --name=Repository --output=mocks --outpkg=mocks
type Repository interface {
	UpsertGauge(models.Metrics) error
	AddCounter(models.Metrics) error
	GetMetricByName(models.MetricName) (models.Metrics, error)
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

func (s *Service) UpdateMetric(m models.Metrics) (err error) {
	err = m.Validate()
	if err != nil {
		return err
	}

	switch m.MType {
	case models.Gauge:
		err = s.r.UpsertGauge(m)
	case models.Counter:
		err = s.r.AddCounter(m)
	default:
		return fmt.Errorf("%w: %s", models.ErrUnknowMetricType, m.MType)
	}

	return err

	
}

func (s *Service) GetMetricByName(m models.MetricName) (models.Metrics, error) {
	if err := m.Validate(); err != nil {
		return models.Metrics{}, err
	}

	resp, err := s.r.GetMetricByName(m)
	if err != nil {
		return models.Metrics{}, err
	}

	return resp, nil
}

func (s *Service) GetAllMetrics() ([]models.Metrics, error) {
	resp, err := s.r.GetAll()
	if err != nil {
		return nil, err
	}

	return resp, nil
}
