package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	
	"github.com/yourusername/bulk-email-platform/internal/config"
	"github.com/yourusername/bulk-email-platform/internal/database"
	"github.com/yourusername/bulk-email-platform/internal/providers"
	"github.com/yourusername/bulk-email-platform/internal/queue"
	"github.com/yourusername/bulk-email-platform/internal/sender"
)

func main() {
	log.Println("Starting Bulk Email Worker...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Initialize provider factory
	factory := providers.NewFactory()

	// Initialize campaign processor
	processor := sender.NewCampaignProcessor(db, factory)

	// Initialize job queue
	jobQueue := queue.NewQueue(redisClient, "campaigns")

	// Create worker pool
	workerPool := queue.NewWorkerPool(5, jobQueue, processor)
	workerPool.Start()

	log.Println("Worker pool started with 5 workers")

	// Start retry processor
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			if err := jobQueue.ProcessRetries(context.Background()); err != nil {
				log.Printf("Error processing retries: %v", err)
			}
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down worker...")
	workerPool.Stop()
	log.Println("Worker exited")
}
