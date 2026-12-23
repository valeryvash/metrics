package metrics

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

func (ctr *Controller) Update(c *gin.Context) {
	var uReq updateRequest

	if err := c.ShouldBindUri(&uReq); err != nil {
		ctr.handleError(c, fmt.Errorf("%w: %w", ErrCantBindUpdateRequest, err))
		return
	}

	m, err := uReq.toModel()
	if err != nil {
		ctr.handleError(c, err)
		return
	}

	ctr.update(c, m)
}

func (ctr *Controller) UpdateJSON(c *gin.Context) {
	var m models.Metrics

	if err := c.ShouldBindJSON(&m); err != nil {
		ctr.handleError(c, fmt.Errorf("%w: %w", ErrCantBindUpdateRequest, err))
		return
	}

	ctr.update(c, m)
}

func (ctr *Controller) update(c *gin.Context, m models.Metrics) {
	if err := ctr.s.UpdateMetric(m); err != nil {
		ctr.handleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}
