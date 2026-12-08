package service

import (
	"errors"
	"fmt"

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

func (s *Service) UpdateMetric(m models.Metrics) error {
	var err error

	err = m.Validate()
	if err != nil {
		return err
	}

	switch m.MType {
	case models.Gauge:
		err = s.r.ReplaceGauge(m)
	case models.Counter:
		err = s.r.AddCounter(m)
	default:
		return fmt.Errorf("%w: %s", models.ErrUnknowMetricType, m.MType)
	}

	return err
}

func validateTypeAndName(mType, name string) error {
	var err error
	if name == "" {
		err = errors.Join(err, models.ErrMetricNameIsEmpty)
	}

	if mType != models.Counter && mType != models.Gauge {
		err = errors.Join(err, fmt.Errorf("%w: %s", models.ErrUnknowMetricType, mType))
	}

	return err
}

func (s *Service) GetMetricByTypeAndName(mType, name string) (models.Metrics, error) {
	if err := validateTypeAndName(mType, name); err != nil {
		return models.Metrics{}, err
	}

	resp, err := s.r.GetMetricByTypeAndName(mType, name)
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
