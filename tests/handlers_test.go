package handlers_test

import (
	"bytes"
	"net/http/httptest"
	"testing"
	"time"

	"food-order-tracker/internal/handlers"
	"food-order-tracker/internal/kafka"
	"food-order-tracker/internal/models"
	"food-order-tracker/internal/repository"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type stubProducer struct{}

func (s *stubProducer) PublishOrderCreated(o models.Order) error { return nil }

func setup(t *testing.T) (*fiber.App, repository.Repository, chan models.Order) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.Order{}, &models.OrderEvent{}); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(db)
	app := fiber.New()
	ch := make(chan models.Order, 10)
	handlers.Register(app, repo, &kafka.Producer{ /* not used in test */ }, ch)
	handlers.RegisterHealth(app)
	return app, repo, ch
}

func TestCreateOrder(t *testing.T) {
	app, _, _ := setup(t)
	body := bytes.NewBufferString(`{"customer_name":"T","address":"A","item":"pizza","size":"small"}`)
	req := httptest.NewRequest("POST", "/orders", body)
	req.Header.Set("content-type", "application/json")

	// Fiber expects timeout in milliseconds as int
	resp, err := app.Test(req, int(5*time.Second.Milliseconds()))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 201 {
		t.Fatalf("want 201 got %d", resp.StatusCode)
	}
}
