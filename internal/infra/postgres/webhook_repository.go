package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"payments/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WebhookRepository struct {
	db *pgxpool.Pool
}

func NewWebhookRepository(db *pgxpool.Pool) *WebhookRepository {
	return &WebhookRepository{
		db: db,
	}
}

func (r *WebhookRepository) Create(
	ctx context.Context,
	event *repository.WebhookEvent,
) (bool, error) {
	query := `
		INSERT INTO webhook_events (
			asaas_event_id,
			payment_id,
			event_type,
			payload
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (asaas_event_id) DO NOTHING
	`

	result, err := r.db.Exec(
		ctx,
		query,
		event.ID,
		nullableString(event.PaymentID),
		event.EventType,
		event.Payload,
	)

	if err != nil {
		return false, fmt.Errorf("create webhook event: %w", err)
	}

	return result.RowsAffected() > 0, nil
}

func (r *WebhookRepository) GetPending(
	ctx context.Context,
	limit int,
) ([]*repository.WebhookEvent, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("limit must be grater than zero")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin webhook transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		WITH pending_events AS (
			SELECT id
			FROM webhook_events
			WHERE status IN ('RECEIVED', 'FAILED')
			ORDER BY created_at
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE webhook_events AS event
		SET
			status = 'PROCESSING',
			attempts = event.attempts + 1
		FROM pending_events
		WHERE event.id = pending_events.id
		RETURNING
			event.asaas_event_id,
			event.event_type,
			event.payment_id,
			event.payload,
			event.status,
			event.attempts,
			event.created_at,
			event.processed_at
	`

	rows, err := tx.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("get pending webhook events: %w", err)
	}

	events := make([]*repository.WebhookEvent, 0)

	for rows.Next() {
		event, err := scanWebhookEvent(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("Scan webhook event: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate webhook events: %w", err)
	}

	rows.Close()

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("Commit webhook transaction: %w", err)
	}

	return events, nil
}

func (r *WebhookRepository) MarkAsProcessing(
	ctx context.Context,
	evendID string,
) error {
	query := `
		UPDATE webhook_events
		SET
			status = 'PROCESSING',
			attempts = attempts + 1
		WHERE asaas_event_id = $1
		  AND status IN ('RECEIVED', 'FAILED')
	`

	result, err := r.db.Exec(ctx, query, evendID)
	if err != nil {
		return fmt.Errorf("mark webhook as processing: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("webhook event cannot be marked as processing")
	}

	return nil
}

func (r *WebhookRepository) MarkAsProcessed(
	ctx context.Context,
	eventID string,
) error {
	query := `
		UPDATE webhook_events
		SET
			status = 'PROCESSED',
			processed_at = NOW()
		WHERE asaas_event_id = $1
		  AND status = 'PROCESSING'
	`

	return r.updateStatus(ctx, query, eventID, "processed")
}

func (r *WebhookRepository) MarkAsFailed(
	ctx context.Context,
	eventID string,
) error {
	query := `
		UPDATE webhook_events
		SET status = 'FAILED'
		WHERE asaas_event_id = $1
		  AND status = 'PROCESSING'
	`

	return r.updateStatus(ctx, query, eventID, "failed")
}

func (r *WebhookRepository) updateStatus(
	ctx context.Context,
	query string,
	eventID string,
	action string,
) error {
	result, err := r.db.Exec(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("mark webhook as %s: %w", action, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("webhook event not found or invalid state: %s", eventID)
	}

	return nil
}

func scanWebhookEvent(row rowScanner) (*repository.WebhookEvent, error) {
	var event repository.WebhookEvent

	var (
		paymentID   sql.NullString
		processedAt sql.NullTime
	)

	err := row.Scan(
		&event.ID,
		&event.EventType,
		&paymentID,
		&event.Payload,
		&event.Status,
		&event.Attempts,
		&event.CreatedAt,
		&processedAt,
	)

	if err != nil {
		return nil, err
	}

	event.PaymentID = paymentID.String

	if processedAt.Valid {
		event.ProcessedAt = &processedAt.Time
	}

	return &event, nil
}

var _ repository.WebhookRepository = (*WebhookRepository)(nil)

// Garante que o erro de ausência de registro seja reconhecível
// caso seja necessário utilizá-lo em outras operações.
var _ = errors.Is
var _ = pgx.ErrNoRows
