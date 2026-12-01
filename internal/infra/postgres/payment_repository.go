package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"payments/internal/domain"
	"payments/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository struct {
	db *pgxpool.Pool
}

func NewPaymentRepository(db *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{
		db: db,
	}
}

func (r *PaymentRepository) Create(
	ctx context.Context,
	payment *domain.Payment,
) error {
	query := `
		INSERT INTO payments (
			payment_id,
			order_id,
			asaas_payment_id,
			external_reference,
			amount,
			payment_method,
			status,
			description,
			customer_name,
			customer_email,
			customer_cpf_cnpj,
			pix_qr_code,
			pix_copy_paste,
			pix_expiration_date,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13, $14, $15, $16
		)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		payment.PaymentID,
		payment.OrderID,
		nullableString(payment.AsaasPaymentID),
		payment.ExternalReference,
		formatAmount(payment.Amount),
		payment.PaymentMethod,
		payment.Status,
		nullableString(payment.Description),
		payment.Customer.Name,
		payment.Customer.Email,
		payment.Customer.CPFCNPJ,
		nullableString(payment.PIXQRCODE),
		nullableString(payment.PIXCopyPaste),
		payment.PIXExpirationDate,
		payment.CreatedAt,
		payment.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}

	return nil
}

func (r *PaymentRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Payment, error) {
	query := `
		SELECT
			payment_id,
			order_id,
			asaas_payment_id,
			external_reference,
			amount,
			payment_method,
			status,
			description,
			customer_name,
			customer_email,
			customer_cpf_cnpj,
			pix_qr_code,
			pix_copy_paste,
			pix_expiration_date,
			created_at,
			updated_at
		FROM payments
		WHERE payment_id = $1
	`

	return r.findOne(ctx, query, id)
}

func (r *PaymentRepository) GetByAsaasPaymentID(
	ctx context.Context,
	asaasPaymentID string,
) (*domain.Payment, error) {
	query := `
		SELECT
			payment_id,
			order_id,
			asaas_payment_id,
			external_reference,
			amount,
			payment_method,
			status,
			description,
			customer_name,
			customer_email,
			customer_cpf_cnpj,
			pix_qr_code,
			pix_copy_paste,
			pix_expiration_date,
			created_at,
			updated_at
		FROM payments
		WHERE asaas_payment_id = $1
	`

	return r.findOne(ctx, query, asaasPaymentID)
}

func (r *PaymentRepository) GetByExternalReference(
	ctx context.Context,
	externalReference string,
) (*domain.Payment, error) {
	query := `
		SELECT
			payment_id,
			order_id,
			asaas_payment_id,
			external_reference,
			amount,
			payment_method,
			status,
			description,
			customer_name,
			customer_email,
			customer_cpf_cnpj,
			pix_qr_code,
			pix_copy_paste,
			pix_expiration_date,
			created_at,
			updated_at
		FROM payments
		WHERE external_reference = $1
	`

	return r.findOne(ctx, query, externalReference)
}

func (r *PaymentRepository) GetAll(
	ctx context.Context,
) ([]*domain.Payment, error) {
	query := `
		SELECT
			payment_id,
			order_id,
			asaas_payment_id,
			external_reference,
			amount,
			payment_method,
			status,
			description,
			customer_name,
			customer_email,
			customer_cpf_cnpj,
			pix_qr_code,
			pix_copy_paste,
			pix_expiration_date,
			created_at,
			updated_at
		FROM payments
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all payments: %w", err)
	}
	defer rows.Close()

	payments := make([]*domain.Payment, 0)

	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}

	return payments, nil
}

func (r *PaymentRepository) Update(
	ctx context.Context,
	payment *domain.Payment,
) error {
	query := `
		UPDATE payments
		SET
			order_id = $2,
			asaas_payment_id = $3,
			external_reference = $4,
			amount = $5,
			payment_method = $6,
			status = $7,
			description = $8,
			customer_name = $9,
			customer_email = $10,
			customer_cpf_cnpj = $11,
			pix_qr_code = $12,
			pix_copy_paste = $13,
			pix_expiration_date = $14,
			updated_at = $15
		WHERE payment_id = $1
	`

	result, err := r.db.Exec(
		ctx,
		query,
		payment.PaymentID,
		payment.OrderID,
		nullableString(payment.AsaasPaymentID),
		payment.ExternalReference,
		formatAmount(payment.Amount),
		payment.PaymentMethod,
		payment.Status,
		nullableString(payment.Description),
		payment.Customer.Name,
		payment.Customer.Email,
		payment.Customer.CPFCNPJ,
		nullableString(payment.PIXQRCODE),
		nullableString(payment.PIXCopyPaste),
		payment.PIXExpirationDate,
		payment.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("update payment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrPaymentNotFound
	}

	return nil
}

func (r *PaymentRepository) findOne(
	ctx context.Context,
	query string,
	args ...any,
) (*domain.Payment, error) {
	row := r.db.QueryRow(ctx, query, args...)

	payment, err := scanPayment(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrPaymentNotFound
		}

		return nil, fmt.Errorf("find payment: %w", err)
	}

	return payment, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPayment(row rowScanner) (*domain.Payment, error) {
	var payment domain.Payment

	var (
		asaasPaymentID sql.NullString
		description    sql.NullString
		pixQRCode      sql.NullString
		pixCopyPaste   sql.NullString
		pixExpiration  sql.NullTime
		amount         string
	)

	err := row.Scan(
		&payment.PaymentID,
		&payment.OrderID,
		&asaasPaymentID,
		&payment.ExternalReference,
		&amount,
		&payment.PaymentMethod,
		&payment.Status,
		&description,
		&payment.Customer.Name,
		&payment.Customer.Email,
		&payment.Customer.CPFCNPJ,
		&pixQRCode,
		&pixCopyPaste,
		&pixExpiration,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	payment.AsaasPaymentID = asaasPaymentID.String
	payment.Description = description.String
	payment.PIXQRCODE = pixQRCode.String
	payment.PIXCopyPaste = pixCopyPaste.String

	if pixExpiration.Valid {
		payment.PIXExpirationDate = &pixExpiration.Time
	}

	payment.Amount, err = parseAmount(amount)
	if err != nil {
		return nil, fmt.Errorf("parse payment amount: %w", err)
	}

	return &payment, nil
}

func formatAmount(amount int64) string {
	return fmt.Sprintf("%d.%02d", amount/100, amount%100)
}

func parseAmount(amount string) (int64, error) {
	parts := strings.Split(amount, ".")

	if len(parts) != 2 || len(parts[1]) != 2 {
		return 0, fmt.Errorf("invalid database amount format: %q", amount)
	}

	reais, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse amount reais: %w", err)
	}

	centavos, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse amount cents: %w", err)
	}

	return reais*100 + centavos, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

var _ repository.PaymentRepository = (*PaymentRepository)(nil)
