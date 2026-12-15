package main

import (
	"errors"
	"log"
	"log/slog"
	"os"

	"github.com/valeryvash/metrics/internal/config"
	"github.com/valeryvash/metrics/internal/logger"
	"github.com/valeryvash/metrics/internal/repository"
	"github.com/valeryvash/metrics/internal/server"
	"github.com/valeryvash/metrics/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	sConfig, err := config.LoadServerConfig(os.Args[1:], os.Environ())
	if err != nil {
		return err
	}

	logger, syncLogger, err := logger.NewLogger(sConfig.LoggerConfig)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)

	defer func() {
		err = errors.Join(err, syncLogger())
	}()

	storage := repository.NewMemStorage()
	serv := service.NewService(storage)

	mux := server.NewServer(server.Option{
		Logger:  logger,
		Config:  sConfig,
		Service: serv,
	})

	if err = mux.ListenAndServe(); err != nil {
		logger.Error("server app failed", slog.Any("error", err))
		return err
	}

	return nil
}
