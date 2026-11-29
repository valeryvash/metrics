package handler

import (
	"net/http"
	"strings"

	models "github.com/valeryvash/metrics/internal/model"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	switch {
	case len(parts) != 4:
		notFoundRequest(w)
		return
	case parts[2] == "":
		notFoundRequest(w)
		return
	}

	var (
		m   models.Metrics
		err error
	)

	m, err = models.NewMetric(parts[1], parts[2], parts[3])
	if err != nil {
		badRequest(w)
		return
	}

	err = h.UpdateMetric(m)
	if err != nil {
		badRequest(w)
		return
	}

	ok(w)
}
