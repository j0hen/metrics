package handler

import (
	"net/http"
)

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.Handle(`/gauge/{metricId}/{value}`, checks(http.HandlerFunc(h.gaugeMetric)))
	mux.HandleFunc(`/gauge`, h.notFound)
	mux.Handle(`/counter/{metricId}/{value}`, checks(http.HandlerFunc(h.counterMetric)))
	mux.HandleFunc(`/counter`, h.notFound)
	mux.HandleFunc(`/`, h.notFound)

	return mux
}
