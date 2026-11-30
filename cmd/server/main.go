package main

import (
	"log"

	"github.com/valeryvash/metrics/internal/engine"
	"github.com/valeryvash/metrics/internal/handler"
	"github.com/valeryvash/metrics/internal/repository"
	"github.com/valeryvash/metrics/internal/service"
)

func main() {
	var (
		serverBindAddress = "localhost:8080"
	)

	storage := repository.NewMemStorage()
	serv := service.NewService(storage)
	h := handler.NewHandler(serv)

	e := engine.NewGinEngine()
	h.RegisterRoutesGIN(e)

	if err := e.Run(serverBindAddress); err != nil {
		log.Fatal(err)
	}
}
