package metrics

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	models "github.com/valeryvash/metrics/internal/model"
)

var (
	ErrCantBindUpdateRequest = errors.New("can't bind update request")
)

type Error struct {
	Message string `json:"message"`
}

func NewError(err error) Error {
	return Error{Message: err.Error()}
}

func (e *Error) Error() string {
	return e.Message
}

func handleError(c *gin.Context, err error) {
	switch {
	case
		errors.Is(err, ErrCantBindUpdateRequest) ||
			errors.Is(err, models.ErrUnknowMetricType) ||
			errors.Is(err, models.ErrMetricShallContainCorrectValue) ||
			errors.Is(err, models.ErrMetricNameIsEmpty):
		c.JSON(http.StatusBadRequest, NewError(err))
	case errors.Is(err, models.ErrMetricNotFoundByName):
		c.JSON(http.StatusNotFound, err)
	default:
		c.JSON(http.StatusInternalServerError, NewError(errors.New("internal server error")))
	}
}
