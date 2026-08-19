package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ramailh/money-transfer-project/internal/domain"
)

type merchantRepository struct {
	db *sql.DB
}

func NewMerchantRepository(db *sql.DB) domain.MerchantRepository {
	return &merchantRepository{db: db}
}

func (r *merchantRepository) GetByID(ctx context.Context, id int64) (*domain.Merchant, error) {
	query := `SELECT id, balance FROM merchants WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var m domain.Merchant
	err := row.Scan(&m.ID, &m.Balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrMerchantNotFound
		}
		return nil, err
	}

	return &m, nil
}

func (r *merchantRepository) DeductBalance(ctx context.Context, id int64, amount float64) error {
	query := `UPDATE merchants SET balance = balance - $1 WHERE id = $2 AND balance >= $1`
	res, err := r.db.ExecContext(ctx, query, amount, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		// Could be not found or insufficient balance. Let's check if they exist.
		_, err := r.GetByID(ctx, id)
		if err != nil {
			return err
		}
		return domain.ErrInsufficientBalance
	}

	return nil
}

func (r *merchantRepository) AddBalance(ctx context.Context, id int64, amount float64) error {
	query := `UPDATE merchants SET balance = balance + $1 WHERE id = $2`
	res, err := r.db.ExecContext(ctx, query, amount, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrMerchantNotFound
	}

	return nil
}
