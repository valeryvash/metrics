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
