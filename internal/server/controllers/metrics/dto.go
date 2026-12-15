package metrics

import models "github.com/valeryvash/metrics/internal/model"

type (
	getByNameRequest struct {
		Type string `uri:"type" binding:"required,oneof=counter gauge"`
		Name string `uri:"name" binding:"required"`
	}

	updateRequest struct {
		getByNameRequest

		Value string `uri:"value" binding:"required"`
	}
)

func (r updateRequest) toModel() (models.Metrics, error) {
	return models.NewMetric(r.Type, r.Name, r.Value)
}
