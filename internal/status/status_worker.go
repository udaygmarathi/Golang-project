package status

import (
	"context"
	"time"

	"food-order-tracker/internal/metrics"
	"food-order-tracker/internal/models"
	"food-order-tracker/internal/repository"
)

type Worker struct {
	repo    repository.Repository
	ch      <-chan models.Order
	stepDur time.Duration
	stopCh  chan struct{}
}

func NewWorker(repo repository.Repository, ch <-chan models.Order, stepMs int) *Worker {
	return &Worker{
		repo:    repo,
		ch:      ch,
		stepDur: time.Duration(stepMs) * time.Millisecond,
		stopCh:  make(chan struct{}),
	}
}

func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case o := <-w.ch:
			go w.progress(ctx, o)
		}
	}
}

func (w *Worker) progress(ctx context.Context, o models.Order) {
	stages := []models.OrderStatus{
		models.StatusPreparing,
		models.StatusCooking,
		models.StatusOutForDelivery,
		models.StatusDelivered,
	}
	current := o.Status
	for _, next := range stages {
		start := time.Now()
		time.Sleep(w.stepDur)
		_ = w.repo.UpdateStatus(ctx, o.OrderID, next)
		_ = w.repo.AppendEvent(ctx, &models.OrderEvent{
			OrderID:   o.OrderID,
			Event:     string(next),
			Timestamp: time.Now(),
		})
		metrics.IncTransition(string(current), string(next))
		metrics.ObserveStep("status_transition", time.Since(start))
		current = next
	}
}

func (w *Worker) Stop() {
	close(w.stopCh)
}
