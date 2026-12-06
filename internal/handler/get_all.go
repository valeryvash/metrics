package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetAll(c *gin.Context) {
	m, err := h.s.GetAllMetrics()
	if err != nil {
		errInternalServerError(c)
		return
	}

	var sBuilder strings.Builder
	for _, v := range m {
		fmt.Fprintf(&sBuilder, "%#v\r\n", v)
	}
	c.String(http.StatusOK, sBuilder.String())
}
