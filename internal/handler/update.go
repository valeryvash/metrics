package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

func (h *Handler) Update(c *gin.Context) {
	var (
		m   models.Metrics
		err error
	)

	m, err = newUpdateRequest(c)
	if err != nil {
		errBadRequest(c)
		return
	}

	err = h.s.UpdateMetric(m)
	if err != nil {
		errBadRequest(c)
		return
	}

	c.Status(http.StatusOK)
}
