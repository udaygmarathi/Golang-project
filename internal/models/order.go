package models

import "time"

type OrderStatus string

const (
	StatusPlaced          OrderStatus = "PLACED"
	StatusPreparing       OrderStatus = "PREPARING"
	StatusCooking         OrderStatus = "COOKING"
	StatusOutForDelivery  OrderStatus = "OUT_FOR_DELIVERY"
	StatusDelivered       OrderStatus = "DELIVERED"
)

type Order struct {
	OrderID      string      `json:"order_id" gorm:"primaryKey;size:40;column:order_id"`
	CustomerName string      `json:"customer_name"`
	Address      string      `json:"address"`
	Item         string      `json:"item"`
	Size         string      `json:"size"`
	Status       OrderStatus `json:"status" gorm:"type:varchar(32)"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Order) TableName() string {
	return "orders"
}

type OrderEvent struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	OrderID   string    `json:"order_id" gorm:"index;size:40"`
	Event     string    `json:"event"`
	Timestamp time.Time `json:"timestamp" gorm:"index"`
	Meta      string    `json:"meta" gorm:"type:jsonb"`
}

func (OrderEvent) TableName() string {
	return "order_events"
}
