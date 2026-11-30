package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	models "github.com/valeryvash/metrics/internal/model"
)

func TestMetricsValidate(t *testing.T) {
	for _, testCase := range []struct {
		name             string
		m                models.Metrics
		expectedErrorsIs []error
	}{
		{
			name:             "ok counter - error is nil",
			m:                models.NewCounter("non_null_metric", 123),
			expectedErrorsIs: nil,
		},
		{
			name:             "ok gauge - error is nil",
			m:                models.NewGauge("non_null_metric", 123.0),
			expectedErrorsIs: nil,
		},
		{
			name: "empty name - err name shall not be empty",
			m: models.Metrics{
				ID:    "",
				MType: models.Counter,
				Delta: new(int64),
				Value: nil,
			},
			expectedErrorsIs: []error{
				models.ErrMetricNameIsEmpty,
			},
		},
		{
			name: "bad metric type - unknown metric type",
			m: models.Metrics{
				ID:    "name",
				MType: "Buzzer",
				Delta: nil,
				Value: nil,
			},
			expectedErrorsIs: []error{
				models.ErrUnknowMetricType,
			},
		},
		{
			name: "bad gauge metric type - must not be nil",
			m: models.Metrics{
				ID:    "name",
				MType: models.Gauge,
				Delta: nil,
				Value: nil,
			},
			expectedErrorsIs: []error{
				models.ErrMustNotBeNil,
			},
		},
		{
			name: "bad counter metric type - must not be nil",
			m: models.Metrics{
				ID:    "name",
				MType: models.Counter,
				Delta: nil,
				Value: nil,
			},
			expectedErrorsIs: []error{
				models.ErrMustNotBeNil,
			},
		},
		{
			name: "unknown metric type and empty name - several errors",
			m: models.Metrics{
				ID:    "",
				MType: "Buzzer",
				Delta: nil,
				Value: nil,
			},
			expectedErrorsIs: []error{
				models.ErrMetricNameIsEmpty,
				models.ErrUnknowMetricType,
			},
		},
		{
			name: "bad counter metric type and empty name - several errors",
			m: models.Metrics{
				ID:    "",
				MType: models.Counter,
				Delta: nil,
				Value: nil,
			},
			expectedErrorsIs: []error{
				models.ErrMustNotBeNil,
				models.ErrMetricNameIsEmpty,
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.m.Validate()

			if len(testCase.expectedErrorsIs) == 0 {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				for _, e := range testCase.expectedErrorsIs {
					require.ErrorIs(t, err, e)
				}
			}
		})
	}

}

func TestMetricNameValidate(t *testing.T) {
	for _, testCase := range []struct {
		name             string
		m                models.MetricName
		expectedErrorsIs []error
	}{
		{
			name:             "ok counter - error is nil",
			m:                models.MetricName{Type: models.Counter, Name: "name"},
			expectedErrorsIs: nil,
		},
		{
			name:             "ok gauge - error is nil",
			m:                models.MetricName{Type: models.Gauge, Name: "name"},
			expectedErrorsIs: nil,
		},
		{
			name: "empty name - err name shall not be empty",
			m:    models.MetricName{Type: models.Gauge, Name: ""},
			expectedErrorsIs: []error{
				models.ErrMetricNameIsEmpty,
			},
		},
		{
			name: "bad metric type - unknown metric type",
			m:    models.MetricName{Type: "Buzzer", Name: "name"},
			expectedErrorsIs: []error{
				models.ErrUnknowMetricType,
			},
		},
		{
			name: "unknown metric type and empty name - several errors",
			m:    models.MetricName{Type: "Buzzer", Name: ""},
			expectedErrorsIs: []error{
				models.ErrMetricNameIsEmpty,
				models.ErrUnknowMetricType,
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.m.Validate()

			if len(testCase.expectedErrorsIs) == 0 {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				for _, e := range testCase.expectedErrorsIs {
					require.ErrorIs(t, err, e)
				}
			}
		})
	}

}
