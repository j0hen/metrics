package service

import (
	models "github.com/j0hen/metrics/internal/model"
)

type Storage interface {
	Update(metric models.Metrics) error
	Get(id string) (models.Metrics, error)
}
