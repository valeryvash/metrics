package models

import (
	"errors"
	"fmt"
	"strconv"
)

const (
	Counter = "counter"
	Gauge   = "gauge"
)

// Metrics is a domen model
// NOTE: Не усложняем пример, вводя иерархическую вложенность структур.
// Органичиваясь плоской моделью.
// Delta и Value объявлены через указатели,
// что бы отличать значение "0", от не заданного значения
// и соответственно не кодировать в структуру.
type Metrics struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"hash,omitempty"`
}

func NewGauge(name string, v float64) Metrics {
	return Metrics{ID: name, MType: Gauge, Value: &v}
}

func NewCounter(name string, d int64) Metrics {
	return Metrics{ID: name, MType: Counter, Delta: &d}
}

func NewMetric(mType string, name string, value string) (Metrics, error) {
	switch mType {
	case Counter:
		delta, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return Metrics{}, fmt.Errorf("%w: %w", ErrMetricShallContainCorrectValue, err)
		}
		return NewCounter(name, delta), nil
	case Gauge:
		value, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return Metrics{}, fmt.Errorf("%w: %w", ErrMetricShallContainCorrectValue, err)
		}
		return NewGauge(name, value), nil
	default:
		return Metrics{}, fmt.Errorf("%w: %s", ErrUnknowMetricType, mType)
	}
}

func (m *Metrics) Validate() error {
	var err error

	if m.ID == "" {
		err = errors.Join(err, ErrMetricNameIsEmpty)
	}
	switch {
	case m.MType == Counter && m.Delta == nil:
		err = errors.Join(err, fmt.Errorf("%s %w", "delta", ErrMustNotBeNil))
	case m.MType == Gauge && m.Value == nil:
		err = errors.Join(err, fmt.Errorf("%s %w", "value", ErrMustNotBeNil))
	case m.MType != Counter && m.MType != Gauge:
		err = errors.Join(err, fmt.Errorf("%w: %s", ErrUnknowMetricType, m.MType))
	}

	return err
}
