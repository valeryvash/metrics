package logging

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

type Logging struct {
	logger *slog.Logger
}

func NewLogging(logger *slog.Logger) *Logging {
	return &Logging{logger: logger}
}

// WithLogging gin based middleware.
func (l *Logging) WithLogging(c *gin.Context) {
	start := time.Now()

	c.Next()

	l.logger.LogAttrs(
		c.Request.Context(),
		slog.LevelInfo,
		"middleware - http request gin",
		slog.String("URI", c.Request.RequestURI),
		slog.String("method", c.Request.Method),
		slog.Duration("duration", time.Since(start)),
		slog.Int("response_size", c.Writer.Size()),
		slog.Int("response_status", c.Writer.Status()),
	)
}
