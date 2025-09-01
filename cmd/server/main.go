package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"food-order-tracker/internal/config"
	"food-order-tracker/internal/db"
	"food-order-tracker/internal/handlers"
	"food-order-tracker/internal/kafka"
	"food-order-tracker/internal/metrics"
	"food-order-tracker/internal/models"
	"food-order-tracker/internal/repository"
	"food-order-tracker/internal/status"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg := config.Load()

	// DB
	gormDB, err := db.Open(cfg.PGDSN)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	if err := db.AutoMigrate(gormDB); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	// Repo
	repo := repository.New(gormDB)

	// Metrics
	metrics.Init()

	// Kafka
	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer producer.Close()

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, "food-order-consumer", repo)
	defer consumer.Close()

	// Status worker
	orderCh := make(chan models.Order, 100)
	worker := status.NewWorker(repo, orderCh, cfg.StatusStepMs)
	defer worker.Stop()

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName: "food-order-tracker",
	})
	handlers.Register(app, repo, producer, orderCh)
	handlers.RegisterHealth(app)
	handlers.RegisterMetrics(app)

	// Run background loops
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go worker.Run(ctx)
	go consumer.Run(ctx)

	// Start server
	go func() {
		addr := ":" + cfg.AppPort
		if err := app.Listen(addr); err != nil {
			log.Printf("fiber stopped: %v", err)
		}
	}()

	// Graceful shutdown
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)
	<-sigc
	log.Println("shutting down...")
	cancel()
	_ = app.Shutdown()
}
