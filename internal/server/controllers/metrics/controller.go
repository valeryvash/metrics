package metrics

import (
	"github.com/gin-gonic/gin"

	models "github.com/valeryvash/metrics/internal/model"
)

//go:generate mockery --name=Service --output=mocks --outpkg=mocks
type Service interface {
	UpdateMetric(models.Metrics) error
	GetMetricByTypeAndName(mType, name string) (models.Metrics, error)
	GetAllMetrics() ([]models.Metrics, error)
}

type Controller struct {
	s Service
}

func NewController(s Service) *Controller {
	return &Controller{s: s}
}

func (ctr *Controller) RegisterController(gr gin.IRouter) {
	gr.POST("/update/:type/:name/:value", ctr.Update)
	gr.GET("/value/:type/:name", ctr.GetByName)
	gr.GET("/", ctr.GetAll)
}
