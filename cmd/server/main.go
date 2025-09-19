package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"location_tracker/internal/cache"
	"location_tracker/internal/config"
	"location_tracker/internal/handler"
	"location_tracker/internal/service"
	store "location_tracker/internal/storage"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.LoadConfig()

	redisStore := store.NewRedisStore(cfg)

	locationCache := cache.NewLocationCache(cfg.CacheTTL, 1*time.Minute)

	locationService := service.NewLocationService(redisStore, locationCache)

	locationHandler := handler.NewLocationHandler(locationService)

	r := mux.NewRouter()
	r.HandleFunc("/api/v1/location", locationHandler.UpdateLocation).Methods("POST")
	r.HandleFunc("/api/v1/location/{device_id}", locationHandler.GetLocation).Methods("GET")
	r.HandleFunc("/api/v1/locations/bulk", locationHandler.GetLocationsBulk).Methods("POST")

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	}).Methods("GET")

	serverAddr := fmt.Sprintf(":%s", cfg.HTTPPort)
	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("Сервер запущен на %s", serverAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка запуска HTTP-сервера: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Получен сигнал завершения, выключаем сервер...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при graceful shutdown сервера: %v", err)
	}
	log.Println("Сервер успешно остановлен.")
}
