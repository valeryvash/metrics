package metrics

import (
	"net/http"

	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

func (ctr *Controller) Update(c *gin.Context) {
	var (
		m   models.Metrics
		err error
	)

	m, err = newUpdateRequest(c)
	if err != nil {
		handleError(c, err)
		return
	}

	err = ctr.s.UpdateMetric(m)
	if err != nil {
		handleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}
