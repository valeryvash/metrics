package repository

import models "github.com/valeryvash/metrics/internal/model"

type metricKey struct {
	mType string
	name  string
}

func getMetricKeyFromMetrics(m models.Metrics) metricKey {
	return metricKey{
		mType: m.MType,
		name:  m.ID,
	}
}

func newMetricKey(mType, name string) metricKey {
	return metricKey{
		mType: mType,
		name:  name,
	}
}
