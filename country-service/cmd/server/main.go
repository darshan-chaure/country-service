package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"country-service/internal/cache"
	"country-service/internal/client"
	"country-service/internal/handler"
	"country-service/internal/service"
)

func main() {
	cache := cache.NewCache()
	client := client.NewClient()
	service := service.NewCountryService(cache, client)
	handler := handler.NewHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/countries/search", handler.SearchCountry)

	server := &http.Server{
		Addr:    ":8000",
		Handler: mux,
	}

	go func() {
		log.Println("Server running on :8000")
		if err := server.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	<-stop

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	server.Shutdown(ctx)
}