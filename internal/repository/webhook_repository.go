package repository

import (
	"context"
	"time"
)

type WebhookEvent struct {
	ID          string
	EventType   string
	PaymentID   string
	Payload     []byte
	Status      string
	Attempts    int
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type WebhookRepository interface {
	Create(ctx context.Context, event *WebhookEvent) (bool, error)
	GetPending(ctx context.Context, limit int) ([]*WebhookEvent, error)
	MarkAsProcessing(ctx context.Context, eventID string) error
	MarkAsProcessed(ctx context.Context, eventID string) error
	MarkAsFailed(ctx context.Context, eventID string) error
}
