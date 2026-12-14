package models

import "errors"

var (
	ErrMetricNameIsEmpty              = errors.New("metric name is empty")
	ErrUnknowMetricType               = errors.New("unkown metric type")
	ErrMustNotBeNil                   = errors.New("must not be nil")
	ErrMetricNotFoundByName           = errors.New("metric not found by name")
	ErrMetricShallContainCorrectValue = errors.New("metric shall contain correct value")
)
