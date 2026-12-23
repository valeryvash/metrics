package logger

import (
	"log/slog"

	"github.com/valeryvash/metrics/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"go.uber.org/zap/zapcore"
)

func NewLogger(c config.LoggerConfig) (*slog.Logger, func() error, error) {
	zapConfig := zap.NewProductionConfig()

	if err := zapConfig.Level.UnmarshalText([]byte(c.Level)); err != nil {
		return nil, nil, err
	}
	zapConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	zapConfig.EncoderConfig.EncodeDuration = zapcore.StringDurationEncoder

	zapLogger, err := zapConfig.Build()
	if err != nil {
		return nil, nil, err
	}

	handler := zapslog.NewHandler(zapLogger.Core())

	return slog.New(handler), zapLogger.Sync, nil
}
