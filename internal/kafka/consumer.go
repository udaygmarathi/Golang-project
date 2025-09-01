package kafka

import (
	"context"
	"log"
	"time"

	"food-order-tracker/internal/metrics"
	"food-order-tracker/internal/repository"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers string
	topic   string
	group   string
	reader  *kafka.Reader
	repo    repository.Repository
}

func NewConsumer(brokers, topic, group string, repo repository.Repository) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{brokers},
		GroupID:        group,
		Topic:          topic,
		MinBytes:       1e3,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	return &Consumer{brokers: brokers, topic: topic, group: group, reader: r, repo: repo}
}

func (c *Consumer) Run(ctx context.Context) {
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("kafka read: %v", err)
			continue
		}
		if err := c.repo.UpsertOrderFromKafka(ctx, m.Value); err != nil {
			log.Printf("kafka upsert: %v", err)
			continue
		}
		metrics.IncOrdersConsumed()
	}
}

func (c *Consumer) Close() {
	if err := c.reader.Close(); err != nil {
		log.Printf("consumer close: %v", err)
	}
}
