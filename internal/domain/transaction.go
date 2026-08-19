package domain

import (
	"context"
	"time"
)

type TransactionStatus string

const (
	StatusPending TransactionStatus = "PENDING"
	StatusSuccess TransactionStatus = "SUCCESS"
	StatusFailed  TransactionStatus = "FAILED"
)

type Transaction struct {
	ID               int64             `json:"id"`
	MerchantID       int64             `json:"merchant_id"`
	Amount           float64           `json:"amount"`
	RecipientAccount string            `json:"recipient_account"`
	RecipientBank    string            `json:"recipient_bank"`
	Status           TransactionStatus `json:"status"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *Transaction) error
	GetByID(ctx context.Context, id int64) (*Transaction, error)
	UpdateStatus(ctx context.Context, id int64, status TransactionStatus) error
}

type PaymentGatewayPublisher interface {
	PublishTransferRequest(ctx context.Context, tx *Transaction) error
}
