package handlers_test

import (
	"context"
	"testing"
	"time"

	"food-order-tracker/internal/models"
	"food-order-tracker/internal/repository"
	"food-order-tracker/internal/status"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestWorkerTransitions(t *testing.T) {
	db, _ := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	_ = db.AutoMigrate(&models.Order{}, &models.OrderEvent{})
	repo := repository.New(db)

	o := models.Order{
		OrderID:      "ORD-X",
		CustomerName: "X", Address: "Y",
		Item: "burger", Size: "large",
		Status:    models.StatusPlaced,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	_ = repo.CreateOrder(context.Background(), &o)

	ch := make(chan models.Order, 1)
	worker := status.NewWorker(repo, ch, 10) // 10ms steps
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go worker.Run(ctx)

	ch <- o
	time.Sleep(200 * time.Millisecond)

	got, _, err := repo.GetOrderWithEvents(context.Background(), "ORD-X")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != models.StatusDelivered {
		t.Fatalf("want DELIVERED got %s", got.Status)
	}
}
