package models

import "errors"

var (
	ErrMetricNameIsEmpty = errors.New("metric name is empty")
	ErrUnknowMetricType  = errors.New("unkown metric type")
	ErrMustNotBeNil      = errors.New("must not be nil")
)
