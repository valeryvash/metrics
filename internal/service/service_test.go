package service_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/valeryvash/metrics/internal/handler"
	models "github.com/valeryvash/metrics/internal/model"
	"github.com/valeryvash/metrics/internal/service"

	sMock "github.com/valeryvash/metrics/internal/service/mocks"
)

var _ handler.Service = (*service.Service)(nil)

func TestUpdateMetric(t *testing.T) {

	for _, testCase := range []struct {
		name          string
		inMetrics     models.Metrics
		repository    func(*sMock.Repository)
		expectedError bool
	}{
		{
			name:          "invalid struct: no name - validation error",
			inMetrics:     models.NewGauge("", 1.5),
			repository:    func(r *sMock.Repository) {},
			expectedError: true,
		},
		{
			name:      "update gauge - ok, UpsertGauge",
			inMetrics: models.NewGauge("alloc", 1.5),
			repository: func(r *sMock.Repository) {
				r.EXPECT().UpsertGauge(models.NewGauge("alloc", 1.5)).Times(1).Return(nil)
			},
			expectedError: false,
		},
		{
			name:      "update counter - ok, AddCounter",
			inMetrics: models.NewCounter("alloc", 1),
			repository: func(r *sMock.Repository) {
				r.EXPECT().AddCounter(models.NewCounter("alloc", 1)).Times(1).Return(nil)
			},
			expectedError: false,
		},
		{
			name:      "valid struct, repo error - error",
			inMetrics: models.NewCounter("alloc", 1),
			repository: func(r *sMock.Repository) {
				r.EXPECT().AddCounter(models.NewCounter("alloc", 1)).Times(1).Return(errors.New("repo error"))
			},
			expectedError: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			mockRepository := sMock.NewRepository(t)
			testCase.repository(mockRepository)

			srv := service.NewService(mockRepository)

			err := srv.UpdateMetric(testCase.inMetrics)

			if testCase.expectedError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGetMetricByName(t *testing.T) {

	for _, testCase := range []struct {
		name          string
		inMetrics     models.MetricName
		repository    func(*sMock.Repository)
		expectedError bool
	}{
		{
			name:          "invalid struct: no name - validation error",
			inMetrics:     models.MetricName{Type: models.Gauge, Name: ""},
			repository:    func(r *sMock.Repository) {},
			expectedError: true,
		},
		{
			name:      "valid struct, success - ok",
			inMetrics: models.MetricName{Type: models.Gauge, Name: "name"},
			repository: func(r *sMock.Repository) {
				m := models.MetricName{Type: models.Gauge, Name: "name"}
				r.EXPECT().GetMetricByName(m).Times(1).Return(models.Metrics{}, nil)
			},
			expectedError: false,
		},
		{
			name:      "repo error",
			inMetrics: models.MetricName{Type: models.Gauge, Name: "name"},
			repository: func(r *sMock.Repository) {
				m := models.MetricName{Type: models.Gauge, Name: "name"}
				r.EXPECT().GetMetricByName(m).Times(1).Return(models.Metrics{}, errors.New("error"))
			},
			expectedError: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			mockRepository := sMock.NewRepository(t)
			testCase.repository(mockRepository)

			srv := service.NewService(mockRepository)

			_, err := srv.GetMetricByName(testCase.inMetrics)

			if testCase.expectedError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGetAll(t *testing.T) {

	for _, testCase := range []struct {
		name          string
		repository    func(*sMock.Repository)
		expectedError bool
	}{
		{
			name: "valid struct, success - ok",
			repository: func(r *sMock.Repository) {
				r.EXPECT().GetAll().Times(1).Return([]models.Metrics{}, nil)
			},
			expectedError: false,
		},
		{
			name: "repo error",
			repository: func(r *sMock.Repository) {
				r.EXPECT().GetAll().Times(1).Return(nil, errors.New("error"))
			},
			expectedError: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			mockRepository := sMock.NewRepository(t)
			testCase.repository(mockRepository)

			srv := service.NewService(mockRepository)

			_, err := srv.GetAllMetrics()

			if testCase.expectedError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
