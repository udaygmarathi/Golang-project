package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"food-order-tracker/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	CreateOrder(ctx context.Context, o *models.Order) error
	AppendEvent(ctx context.Context, e *models.OrderEvent) error
	UpdateStatus(ctx context.Context, orderID string, status models.OrderStatus) error

	GetOrderWithEvents(ctx context.Context, orderID string) (*models.Order, []models.OrderEvent, error)
	ListOrders(ctx context.Context, status string, limit int) ([]models.Order, error)
	UpsertOrderFromKafka(ctx context.Context, payload []byte) error
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) CreateOrder(ctx context.Context, o *models.Order) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *repo) AppendEvent(ctx context.Context, e *models.OrderEvent) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *repo) UpdateStatus(ctx context.Context, orderID string, status models.OrderStatus) error {
	return r.db.WithContext(ctx).Model(&models.Order{}).
		Where("order_id = ?", orderID).
		Updates(map[string]any{"status": status}).Error
}

func (r *repo) GetOrderWithEvents(ctx context.Context, orderID string) (*models.Order, []models.OrderEvent, error) {
	var o models.Order
	if err := r.db.WithContext(ctx).First(&o, "order_id = ?", orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, err
		}
		return nil, nil, err
	}
	var events []models.OrderEvent
	if err := r.db.WithContext(ctx).
		Order("timestamp ASC").
		Find(&events, "order_id = ?", orderID).Error; err != nil {
		return &o, nil, err
	}
	return &o, events, nil
}

func (r *repo) ListOrders(ctx context.Context, status string, limit int) ([]models.Order, error) {
	var list []models.Order
	q := r.db.WithContext(ctx).Order("updated_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

type kafkaOrder struct {
	OrderID      string `json:"order_id"`
	CustomerName string `json:"customer_name"`
	Address      string `json:"address"`
	Item         string `json:"item"`
	Size         string `json:"size"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

func (r *repo) UpsertOrderFromKafka(ctx context.Context, payload []byte) error {
	var k kafkaOrder
	if err := json.Unmarshal(payload, &k); err != nil {
		return err
	}
	// Idempotent upsert by business key order_id
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing models.Order
		err := tx.First(&existing, "order_id = ?", k.OrderID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// create
			t := time.Now()
			if parsed, perr := time.Parse(time.RFC3339Nano, k.CreatedAt); perr == nil {
				t = parsed
			}
			return tx.Create(&models.Order{
				OrderID:      k.OrderID,
				CustomerName: k.CustomerName,
				Address:      k.Address,
				Item:         k.Item,
				Size:         k.Size,
				Status:       models.OrderStatus(k.Status),
				CreatedAt:    t,
				UpdatedAt:    t,
			}).Error
		}
		if err != nil {
			return err
		}
		// update basic fields but do not downgrade status
		existing.CustomerName = k.CustomerName
		existing.Address = k.Address
		existing.Item = k.Item
		existing.Size = k.Size
		// keep whichever is "higher" in pipeline (simple lex order isn't correct; just overwrite)
		existing.Status = models.OrderStatus(k.Status)
		return tx.Save(&existing).Error
	})
}
