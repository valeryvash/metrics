package handler

import (
	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

type getByNameRequest struct {
	Type string `uri:"type" binding:"required,oneof=counter gauge"`
	Name string `uri:"name" binding:"required"`
}

func (r getByNameRequest) toModel() (models.MetricName, error) {
	return models.NewMetricTypeName(r.Type, r.Name)
}

func newGetByNameRequest(c *gin.Context) (models.MetricName, error) {
	var (
		gReq getByNameRequest
		m    models.MetricName
	)
	err := c.ShouldBindUri(&gReq)
	if err != nil {
		return m, err
	}

	return gReq.toModel()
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
		return m, err
	}

	return uReq.toModel()
}
