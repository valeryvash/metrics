package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/valeryvash/metrics/internal/config"
	"github.com/valeryvash/metrics/internal/server/controllers/metrics"
	"github.com/valeryvash/metrics/internal/server/middleware/gzipmw"
	"github.com/valeryvash/metrics/internal/server/middleware/logging"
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
		logging.NewLogging(o.Logger).WithLogging,
	)

	mainGroup := router.Group("/")
	{
		metrics.NewController(o.Service, *o.Logger).RegisterController(mainGroup)
	}

	h := gzipmw.WithGzip(router)

	return &http.Server{
		Addr:              o.Config.BindAddress,
		Handler:           h,
		ReadHeaderTimeout: o.Config.ReadHeaderTimeout,
	}
}
