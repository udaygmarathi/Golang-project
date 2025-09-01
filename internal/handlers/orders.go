package handlers

import (
	"context"
	"net/http"
	"time"

	"food-order-tracker/internal/kafka"
	"food-order-tracker/internal/metrics"
	"food-order-tracker/internal/models"
	"food-order-tracker/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CreateOrderReq struct {
	CustomerName string `json:"customer_name"`
	Address      string `json:"address"`
	Item         string `json:"item"`
	Size         string `json:"size"`
}

func Register(app *fiber.App, repo repository.Repository, producer *kafka.Producer, orderCh chan<- models.Order) {
	// Middleware for basic metrics
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		metrics.ObserveHTTP(c.Route().Path, c.Method(), c.Response().StatusCode(), time.Since(start))
		return err
	})

	app.Post("/orders", func(c *fiber.Ctx) error {
		var req CreateOrderReq
		if err := c.BodyParser(&req); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid json"})
		}
		if req.CustomerName == "" || req.Address == "" || req.Item == "" {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "missing fields"})
		}
		switch req.Size {
		case "small", "medium", "large":
		default:
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid size"})
		}

		now := time.Now()
		id := "ORD-" + uuid.New().String()
		order := models.Order{
			OrderID:      id,
			CustomerName: req.CustomerName,
			Address:      req.Address,
			Item:         req.Item,
			Size:         req.Size,
			Status:       models.StatusPlaced,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		ctx := context.Background()
		if err := repo.CreateOrder(ctx, &order); err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "db create failed"})
		}

		// Events: CREATED then PLACED
		_ = repo.AppendEvent(ctx, &models.OrderEvent{
			OrderID:   id,
			Event:     "CREATED",
			Timestamp: now,
			Meta:      `{"source":"api"}`,
		})
		_ = repo.AppendEvent(ctx, &models.OrderEvent{
			OrderID:   id,
			Event:     string(models.StatusPlaced),
			Timestamp: now,
		})

		// Produce Kafka message
		_ = producer.PublishOrderCreated(order)

		// Send to progression worker
		select {
		case orderCh <- order:
		default:
			// if channel is full, ignore
		}

		metrics.IncOrdersProduced()
		return c.Status(http.StatusCreated).JSON(fiber.Map{"order_id": id})
	})

	app.Get("/orders/:order_id", func(c *fiber.Ctx) error {
		id := c.Params("order_id")
		o, evts, err := repo.GetOrderWithEvents(c.Context(), id)
		if err != nil {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}
		return c.JSON(fiber.Map{"order": o, "events": evts})
	})

	app.Get("/orders", func(c *fiber.Ctx) error {
		status := c.Query("status")
		limit := 20
		if v := c.QueryInt("limit"); v > 0 && v <= 100 {
			limit = v
		}
		list, err := repo.ListOrders(c.Context(), status, limit)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "list failed"})
		}
		return c.JSON(list)
	})
}
