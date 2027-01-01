package repository

import (
	"errors"
	"fmt"

	"github.com/j0hen/metrics/internal/model"
)

type Storage struct {
	data map[string]model.Metrics
}

func NewStorage() *Storage {
	return &Storage{
		data: make(map[string]model.Metrics),
	}
}

func (s *Storage) Update(metric model.Metrics) error {
	if (metric.Value != nil) == (metric.Delta != nil) {
		// XOR: должно быть определено только одно значение
		return errors.New("Either Value or Delta must be specified!")
	}
	if metric.Value != nil {
		s.data[metric.ID] = metric
		return nil
	} else {
		_, ok := s.data[metric.ID]
		if ok {
			*s.data[metric.ID].Delta += *metric.Delta
		} else {
			s.data[metric.ID] = metric
		}
	}
	return nil
}

func (s *Storage) Get(id string) (model.Metrics, error) {
	value, ok := s.data[id]

	if !ok {
		return model.Metrics{}, fmt.Errorf("Metric with ID %s was not found", id)
	}

	return value, nil
}
