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
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	ctx := context.Background()

	// Initialize PostgreSQL connection pool
	db, err := database.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(ctx, db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// Initialize Redis cache
	redisCache, err := cache.NewRedisCache(ctx)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisCache.Close()

	// Initialize layers
	repo := auth.NewRepository(db)
	service := auth.NewService(repo, redisCache)
	handler := auth.NewHandler(service)

	// Setup router
	r := chi.NewRouter()
	r.Use(corsmw.CORS)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", handler.HealthCheck)
	r.Post("/api/auth/register", handler.Register)
	r.Post("/api/auth/login", handler.Login)

	r.Group(func(r chi.Router) {
		r.Use(auth.JWTMiddleware)
		r.Get("/api/auth/profile", handler.GetProfile)
	})

	// Start server
	port := os.Getenv("AUTH_SERVICE_PORT")
	if port == "" {
		port = "8081"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("auth-service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down auth-service...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
