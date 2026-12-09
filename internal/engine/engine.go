package engine

import "github.com/gin-gonic/gin"

func NewGinEngine() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	e := gin.New()
	e.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	return e
}
