package domain

import "context"

type Merchant struct {
	ID      int64   `json:"id"`
	Balance float64 `json:"balance"`
}

type MerchantRepository interface {
	GetByID(ctx context.Context, id int64) (*Merchant, error)
	DeductBalance(ctx context.Context, id int64, amount float64) error
	AddBalance(ctx context.Context, id int64, amount float64) error
}
