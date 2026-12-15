package metrics

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	models "github.com/valeryvash/metrics/internal/model"
)

const (
	sourceURI  = "uri"
	sourceJSON = "json"
)

//go:generate mockery --name=Service --output=mocks --outpkg=mocks
type Service interface {
	UpdateMetric(models.Metrics) error
	GetMetricByTypeAndName(mType, name string) (models.Metrics, error)
	GetAllMetrics() ([]models.Metrics, error)
}

type Controller struct {
	s Service
	l slog.Logger
}

func NewController(s Service, l slog.Logger) *Controller {
	return &Controller{s: s, l: l}
}

func (ctr *Controller) RegisterController(gr gin.IRouter) {
	gr.POST("/update/", ctr.UpdateJSON)
	gr.POST("/update/:type/:name/:value", ctr.Update)

	gr.POST("/value/", ctr.GetByNameJSON)
	gr.GET("/value/:type/:name", ctr.GetByName)

	gr.GET("/", ctr.GetAll)
}
