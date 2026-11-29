package handler

import (
	"net/http"
	"strings"

	models "github.com/valeryvash/metrics/internal/model"
)

//go:generate mockery --name=Service --output=mocks --outpkg=mocks
type Service interface {
	UpdateMetric(models.Metrics) error
}

type Handler struct {
	Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/update/"):
		h.Update(w, r)
	default:
		badRequest(w)
	}
}

func badRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
}

func notFoundRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
}

func ok(w http.ResponseWriter) {
	w.Header().Add("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
}
