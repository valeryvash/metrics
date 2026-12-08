package handler

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const nilConst = ""

func (h *Handler) GetAll(c *gin.Context) {
	m, err := h.s.GetAllMetrics()
	if err != nil {
		errInternalServerError(c)
		return
	}

	var sBuilder strings.Builder
	sBuilder.WriteString("<!DOCTYPE html><html><body>")
	for _, v := range m {
		temp := fmt.Sprintf("<br> ID: %s | MType: %s | Delta: %s | Value: %s | Hash: %s </br>",
			html.EscapeString(v.ID),
			html.EscapeString(v.MType),
			getStringFromInt64(v.Delta),
			getStringFromFloat(v.Value),
			html.EscapeString(v.Hash),
		)
		sBuilder.WriteString(temp)
	}
	sBuilder.WriteString("</body></html>")

	c.Data(http.StatusOK, "text/html", []byte(sBuilder.String()))
}

func getStringFromInt64(i *int64) string {
	if i == nil {
		return nilConst
	}
	return strconv.FormatInt(*i, 10)
}

func getStringFromFloat(i *float64) string {
	if i == nil {
		return nilConst
	}
	return strconv.FormatFloat(*i, 'f', -1, 64)
}
