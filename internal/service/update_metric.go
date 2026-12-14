package service

import (
	"fmt"

	models "github.com/valeryvash/metrics/internal/model"
)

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
