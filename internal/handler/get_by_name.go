package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

func (h *Handler) GetByName(c *gin.Context) {
	var (
		gReq getByNameRequest
		err  error
	)

	gReq, err = newGetByNameRequest(c)
	if err != nil {
		errBadRequest(c)
		return
	}

	metric, err := h.s.GetMetricByTypeAndName(gReq.Type, gReq.Name)
	if err != nil {
		if errors.Is(err, models.ErrMetricNotFoundByName) {
			errNotFound(c)
			return
		}
		errInternalServerError(c)
		return
	}

	v, err := getValueFromMetricsByType(metric)
	if err != nil {
		errBadRequest(c)
	}
	c.String(http.StatusOK, v)
}

func getValueFromMetricsByType(m models.Metrics) (string, error) {
	switch m.MType {
	case models.Gauge:
		return strconv.FormatFloat(*m.Value, 'f', -1, 64), nil
	case models.Counter:
		return strconv.FormatInt(*m.Delta, 10), nil
	default:
		return "", fmt.Errorf("%w: %s", models.ErrUnknowMetricType, m.MType)
	}
}
