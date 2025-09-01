package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"food-order-tracker/internal/models"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	brokers string
	topic   string
	writer  *kafka.Writer
}

func NewProducer(brokers, topic string) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 50 * time.Millisecond,
	}
	return &Producer{brokers: brokers, topic: topic, writer: w}
}

func (p *Producer) PublishOrderCreated(o models.Order) error {
	payload := map[string]any{
		"order_id":      o.OrderID,
		"customer_name": o.CustomerName,
		"address":       o.Address,
		"item":          o.Item,
		"size":          o.Size,
		"status":        string(o.Status),
		"created_at":    o.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	b, _ := json.Marshal(payload)
	msg := kafka.Message{
		Key:   []byte(o.OrderID),
		Value: b,
		Time:  time.Now(),
	}
	return p.writer.WriteMessages(context.Background(), msg)
}

func (p *Producer) Close() {
	if err := p.writer.Close(); err != nil {
		log.Printf("producer close: %v", err)
	}
}
