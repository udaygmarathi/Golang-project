package handlers_test

import (
	"context"
	"testing"
	"time"

	"food-order-tracker/internal/models"
	"food-order-tracker/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.Order{}, &models.OrderEvent{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCreateAndFetch(t *testing.T) {
	db := testDB(t)
	repo := repository.New(db)

	order := &models.Order{
		OrderID:      "ORD-1",
		CustomerName: "Bob",
		Address:      "Somewhere",
		Item:         "pizza", Size: "small",
		Status:    models.StatusPlaced,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := repo.CreateOrder(context.Background(), order); err != nil {
		t.Fatal(err)
	}
	if err := repo.AppendEvent(context.Background(), &models.OrderEvent{
		OrderID: "ORD-1", Event: "CREATED", Timestamp: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	got, events, err := repo.GetOrderWithEvents(context.Background(), "ORD-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.OrderID != "ORD-1" {
		t.Fatal("wrong id")
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
}
