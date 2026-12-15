package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/valeryvash/metrics/internal/config"
	"github.com/valeryvash/metrics/internal/server/controllers/metrics"
	"github.com/valeryvash/metrics/internal/server/middleware"
)

type Option struct {
	Logger  *slog.Logger
	Config  config.ServerConfig
	Service metrics.Service
}

func NewServer(o Option) *http.Server {
	router := gin.New()

	router.Use(
		gin.Recovery(),
		middleware.WithLogging(o.Logger),
	)

	mainGroup := router.Group("/")
	{
		metrics.NewController(o.Service, *o.Logger).RegisterController(mainGroup)
	}

	return &http.Server{
		Addr:              o.Config.BindAddress,
		Handler:           router,
		ReadHeaderTimeout: o.Config.ReadHeaderTimeout,
	}
}
