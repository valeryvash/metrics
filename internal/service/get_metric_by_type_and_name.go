package service

import (
	"errors"
	"fmt"

	models "github.com/valeryvash/metrics/internal/model"
)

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
