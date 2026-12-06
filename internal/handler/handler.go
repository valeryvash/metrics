package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	models "github.com/valeryvash/metrics/internal/model"
)

//go:generate mockery --name=Service --output=mocks --outpkg=mocks
type Service interface {
	UpdateMetric(models.Metrics) error
	GetMetricByName(models.MetricName) (models.Metrics, error)
	GetAllMetrics() ([]models.Metrics, error)
}

type Handler struct {
	s Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s: s}
}

func (h *Handler) RegisterRoutesGIN(e *gin.Engine) {
	e.POST("/update/:type/:name/:value", h.Update)
	e.GET("/value/:type/:name", h.GetByName)
	e.GET("/", h.GetAll)

	e.NoRoute(errNotFound)
	e.NoMethod(errBadRequest)
}

func errBadRequest(c *gin.Context) {
	c.Status(http.StatusBadRequest)
}

func errInternalServerError(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}

func errNotFound(c *gin.Context) {
	c.Status(http.StatusNotFound)
}
