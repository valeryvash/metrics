package service

import models "github.com/valeryvash/metrics/internal/model"

func (s *Service) GetAllMetrics() ([]models.Metrics, error) {
	resp, err := s.r.GetAll()
	if err != nil {
		return nil, err
	}

	return resp, nil
}
