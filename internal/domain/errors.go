package domain

import "errors"

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrMerchantNotFound    = errors.New("merchant not found")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrInternal            = errors.New("internal server error")
)
