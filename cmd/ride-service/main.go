package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/artiomcovali/rideshare/internal/auth"
	"github.com/artiomcovali/rideshare/internal/cache"
	"github.com/artiomcovali/rideshare/internal/database"
	corsmw "github.com/artiomcovali/rideshare/internal/middleware"
	"github.com/artiomcovali/rideshare/internal/ride"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	ctx := context.Background()

	db, err := database.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(ctx, db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	redisCache, err := cache.NewRedisCache(ctx)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisCache.Close()

	repo := ride.NewRepository(db)
	service := ride.NewService(repo, redisCache)
	handler := ride.NewHandler(service)

	r := chi.NewRouter()
	r.Use(corsmw.CORS)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", handler.HealthCheck)

	r.Group(func(r chi.Router) {
		r.Use(auth.JWTMiddleware)

		// Rider endpoints
		r.Post("/api/rides", handler.CreateRide)
		r.Get("/api/rides/my", handler.ListMyRides)
		r.Get("/api/rides/{id}", handler.GetRide)
		r.Patch("/api/rides/{id}/status", handler.UpdateStatus)

		// Driver endpoints
		r.Get("/api/rides/available", handler.ListAvailableRides)
		r.Post("/api/rides/{id}/accept", handler.AcceptRide)
	})

	port := os.Getenv("RIDE_SERVICE_PORT")
	if port == "" {
		port = "8082"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("ride-service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down ride-service...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
