package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// WithLogging gin based middleware.
func WithLogging(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		logger.LogAttrs(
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
}
