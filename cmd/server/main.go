package main

import (
	"log"
	"net/http"

	"github.com/valeryvash/metrics/internal/handler"
	"github.com/valeryvash/metrics/internal/repository"
	"github.com/valeryvash/metrics/internal/service"
)

func main() {
	storage := repository.NewMemStorage()
	serv := service.NewService(storage)
	h := handler.NewHandler(serv)

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: h,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
