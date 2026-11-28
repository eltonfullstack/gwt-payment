package domain

type PaymentStatus string

const (
	PaymentStatusCreating  PaymentStatus = "CREATING"
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusConfirmed PaymentStatus = "CONFIRMED"
	PaymentStatusApproved  PaymentStatus = "APPROVED"
	PaymentStatusReproved  PaymentStatus = "REPROVED"
	PaymentStatusCanceled  PaymentStatus = "CANCELED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
	PaymentStatusExpired   PaymentStatus = "EXPIRED"
)

func (s PaymentStatus) IsValid() bool {
	switch s {
	case PaymentStatusCreating,
		PaymentStatusPending,
		PaymentStatusConfirmed,
		PaymentStatusApproved,
		PaymentStatusReproved,
		PaymentStatusCanceled,
		PaymentStatusRefunded,
		PaymentStatusExpired:
		return true
	default:
		return false
	}
}
