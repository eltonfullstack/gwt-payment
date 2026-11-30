package repository

import (
	"context"
	"payments/internal/domain"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *domain.Payment) error
	GetByID(ctx context.Context, id string) (*domain.Payment, error)
	GetByAsaasPaymentID(ctx context.Context, asaasPaymentID string) (*domain.Payment, error)
	GetByExternalReference(ctx context.Context, externalReference string) (*domain.Payment, error)
	GetAll(context context.Context) ([]*domain.Payment, error)
	Update(ctx context.Context, payment *domain.Payment) error
}
