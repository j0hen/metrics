package handler

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/j0hen/metrics/internal/model"
	"github.com/j0hen/metrics/internal/service"
)

var metricNameRegexp = regexp.MustCompile(`^[a-z][a-zA-Z0-9_]+$`)
var metricValueInt = regexp.MustCompile(`[0-9]+`)
var metricValueFloat = regexp.MustCompile(`[0-9]+\.[0-9]+`)

type Handler struct {
	storage service.Storage
}

func NewHandler(newStorage service.Storage) *Handler {
	return &Handler{
		storage: newStorage,
	}
}

func (h *Handler) gaugeMetric(res http.ResponseWriter, req *http.Request) {
	if !metricNameRegexp.MatchString(req.PathValue("metricId")) || !metricValueFloat.MatchString(req.PathValue("value")) {
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte("Incorrect metric name or value format"))
		return
	}

	value, err := strconv.ParseFloat(req.PathValue("value"), 64)

	if err != nil {
		panic(err)
	}

	err = h.storage.Update(model.Metrics{
		ID:    req.PathValue("metricId"),
		MType: model.Gauge,
		Value: &value,
	})

	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("Unable to update provided metric"))
	} else {
		res.WriteHeader(http.StatusOK)
	}
}

func (h *Handler) counterMetric(res http.ResponseWriter, req *http.Request) {
	if !metricNameRegexp.MatchString(req.PathValue("metricId")) || !metricValueInt.MatchString(req.PathValue("value")) {
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte("Incorrect metric name or value format"))
		return
	}

	value, err := strconv.ParseInt(req.PathValue("value"), 10, 64)

	if err != nil {
		panic(err)
	}

	err = h.storage.Update(model.Metrics{
		ID:    req.PathValue("metricId"),
		MType: model.Counter,
		Delta: &value,
	})

	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("Unable to update provided metric"))
	} else {
		res.WriteHeader(http.StatusOK)
	}
}

func (h *Handler) notFound(res http.ResponseWriter, req *http.Request) {
	res.WriteHeader(http.StatusNotFound)
}
