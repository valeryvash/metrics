package main

import (
	"log"
	"os"

	"github.com/valeryvash/metrics/internal/config"
	"github.com/valeryvash/metrics/internal/engine"
	"github.com/valeryvash/metrics/internal/handler"
	"github.com/valeryvash/metrics/internal/repository"
	"github.com/valeryvash/metrics/internal/service"
)

func main() {
	sConfig, err := config.LoadServerConfig(os.Args[1:], os.Environ())
	if err != nil {
		log.Fatal(err)
	}

	storage := repository.NewMemStorage()
	serv := service.NewService(storage)
	h := handler.NewHandler(serv)

	e := engine.NewGinEngine()
	h.RegisterRoutesGIN(e)

	if err = e.Run(sConfig.BindAddress); err != nil {
		log.Fatal(err)
	}
}
