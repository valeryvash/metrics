package metrics

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

func (ctr *Controller) GetByName(c *gin.Context) {
	var gReq getByNameRequest
	if err := c.ShouldBindUri(&gReq); err != nil {
		ctr.handleError(c, fmt.Errorf("%w: %w", ErrCantBindUpdateRequest, err))
		return
	}

	ctr.getByName(c, gReq.Type, gReq.Name, sourceURI)
}

func (ctr *Controller) GetByNameJSON(c *gin.Context) {
	var m models.Metrics
	if err := c.ShouldBindJSON(&m); err != nil {
		ctr.handleError(c, fmt.Errorf("%w: %w", ErrCantBindUpdateRequest, err))
		return
	}

	ctr.getByName(c, m.MType, m.ID, sourceJSON)
}

func (ctr *Controller) getByName(
	c *gin.Context,
	mType string,
	name string,
	source string,
) {
	var (
		m     models.Metrics
		value string
		err   error
	)
	m, err = ctr.s.GetMetricByTypeAndName(mType, name)
	if err != nil {
		ctr.handleError(c, err)
		return
	}

	switch source {
	case sourceURI:
		value, err = getValueFromMetricsByType(m)
		if err != nil {
			ctr.handleError(c, err)
			return
		}
		c.String(http.StatusOK, value)
	case sourceJSON:
		c.JSON(http.StatusOK, m)
	default:
		ctr.handleError(c, fmt.Errorf("unknown source: %s", source))
	}
}

func getValueFromMetricsByType(m models.Metrics) (string, error) {
	switch m.MType {
	case models.Gauge:
		if m.Value == nil {
			return "", fmt.Errorf("%w: value", ErrMetricValueIsNil)
		}
		return strconv.FormatFloat(*m.Value, 'f', -1, 64), nil
	case models.Counter:
		if m.Delta == nil {
			return "", fmt.Errorf("%w: delta", ErrMetricValueIsNil)
		}
		return strconv.FormatInt(*m.Delta, 10), nil
	default:
		return "", fmt.Errorf("stored metric has unknown type: %s", m.MType)
	}
}
