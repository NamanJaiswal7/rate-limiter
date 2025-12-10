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

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"rate-limiter/config"
	"rate-limiter/internal/limiter"
	"rate-limiter/internal/metrics" // "rate-limiter" must match go.mod module name
	"rate-limiter/internal/middleware"
)

func main() {
	// 1. Load Config
	cfg := config.LoadConfig()

	// 2. Initialize Metrics
	metrics.Init()

	// 3. Connect to Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis at %s: %v", cfg.RedisAddr, err)
		// We process anyway, but limiter might fail. 
		// "Human" like: proceed but log. In prod, maybe fatal.
	} else {
		log.Println("Connected to Redis")
	}

	// 4. Initialize Limiter
	rateLimiter := limiter.NewRedisLimiter(redisClient)

	// 5. Setup Router
	r := mux.NewRouter()

	// 6. Metrics Endpoint (Not rate limited usually, or on separate port)
	r.Handle("/metrics", promhttp.Handler())

	// 7. API Endpoints
	api := r.PathPrefix("/api").Subrouter()
	
	// Apply Rate Limiting Middleware
	api.Use(middleware.RateLimitMiddleware(rateLimiter, cfg.RateLimit, cfg.WindowDuration))

	api.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	}).Methods("GET")
	
	api.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		// Simulate some work
		time.Sleep(10 * time.Millisecond)
		w.Write([]byte(`{"user": "johndoe", "status": "active"}`))
	}).Methods("GET")

	// 8. Start Server
	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		log.Printf("Starting server on port %s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful Shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}
	log.Println("Server exited")
}
