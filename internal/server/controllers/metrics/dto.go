package metrics

import (
	"fmt"

	"github.com/gin-gonic/gin"

	models "github.com/valeryvash/metrics/internal/model"
)

type getByNameRequest struct {
	Type string `uri:"type" binding:"required,oneof=counter gauge"`
	Name string `uri:"name" binding:"required"`
}

func newGetByNameRequest(c *gin.Context) (getByNameRequest, error) {
	var (
		gReq getByNameRequest
		err  error
	)
	err = c.ShouldBindUri(&gReq)
	if err != nil {
		return getByNameRequest{}, fmt.Errorf("%w: %w", ErrCantBindUpdateRequest, err)
	}

	return gReq, nil
}

type updateRequest struct {
	getByNameRequest

	Value string `uri:"value" binding:"required"`
}

func (r updateRequest) toModel() (models.Metrics, error) {
	return models.NewMetric(r.Type, r.Name, r.Value)
}

func newUpdateRequest(c *gin.Context) (models.Metrics, error) {
	var (
		uReq updateRequest
		m    models.Metrics
	)
	err := c.ShouldBindUri(&uReq)
	if err != nil {
		return m, fmt.Errorf("%w: %w", ErrCantBindUpdateRequest, err)
	}

	return uReq.toModel()
}
