package domain

import "time"

type PaymentMethod string

const (
	PaymentMethodPIX PaymentMethod = "PIX"
)

type Customer struct {
	Name    string
	Email   string
	CPFCNPJ string
}

type Payment struct {
	PaymentID         string
	OrderID           string
	AsaasPaymentID    string
	ExternalReference string
	Amount            int64
	PaymentMethod     PaymentMethod
	Status            PaymentStatus
	Description       string
	Customer          Customer
	PIXQRCODE         string
	PIXCopyPaste      string
	PIXExpirationDate *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type NewPaymentInput struct {
	PaymentID   string
	OrderID     string
	Amount      int64
	Description string
	Customer    Customer
}

func NewPayment(input NewPaymentInput) (*Payment, error) {

	if input.PaymentID == "" {
		return nil, ErrInvalidPaymentID
	}

	if input.OrderID == "" {
		return nil, ErrInvalidOrderID
	}

	if input.Amount <= 0 {
		return nil, ErrInvalidPaymentAmount
	}

	if input.Customer.Name == "" || input.Customer.Email == "" || input.Customer.CPFCNPJ == "" {
		return nil, ErrInvalidCustomer
	}

	now := time.Now()

	return &Payment{
		PaymentID:         input.PaymentID,
		OrderID:           input.OrderID,
		ExternalReference: input.PaymentID,
		Amount:            input.Amount,
		PaymentMethod:     PaymentMethodPIX,
		Status:            PaymentStatusCreating,
		Description:       input.Description,
		Customer:          input.Customer,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

func (p *Payment) ChangeStatus(status PaymentStatus) error {

	if !status.IsValid() {
		return ErrInvalidPaymentStatus
	}

	if p.Status == status {
		return nil
	}

	if !p.CanTransitionTo(status) {
		return ErrInvalidPaymentTransition
	}

	p.Status = status
	p.UpdatedAt = time.Now()

	return nil
}

func (p *Payment) CanTransitionTo(status PaymentStatus) bool {

	switch p.Status {
	case PaymentStatusCreating:
		return status == PaymentStatusPending
	case PaymentStatusPending:
		return status == PaymentStatusConfirmed ||
			status == PaymentStatusApproved ||
			status == PaymentStatusReproved ||
			status == PaymentStatusCanceled ||
			status == PaymentStatusExpired
	case PaymentStatusConfirmed:
		return status == PaymentStatusApproved

	case PaymentStatusApproved:
		return status == PaymentStatusRefunded

	default:
		return false
	}
}
