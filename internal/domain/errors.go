package domain

import "errors"

var (
	ErrInvalidPaymentID          = errors.New("invalid payment ID")
	ErrInvalidOrderID            = errors.New("invalid order ID")
	ErrInvalidPaymentAmount      = errors.New("invalid payment amount")
	ErrInvalidPaymentStatus      = errors.New("invalid payment status")
	ErrInvalidPaymentMethod      = errors.New("invalid payment method")
	ErrInvalidPaymentTransaction = errors.New("invalid payment transaction")
	ErrPaymentNotFound           = errors.New("payment not found")
	ErrInvalidCustomer           = errors.New("invalid customer information")
)
