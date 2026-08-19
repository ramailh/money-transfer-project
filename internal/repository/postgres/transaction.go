package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ramailh/money-transfer-project/internal/domain"
)

type transactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) domain.TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	query := `
		INSERT INTO transactions (merchant_id, amount, recipient_account, recipient_bank, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	err := r.db.QueryRowContext(ctx, query, tx.MerchantID, tx.Amount, tx.RecipientAccount, tx.RecipientBank, tx.Status, tx.CreatedAt, tx.UpdatedAt).Scan(&tx.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *transactionRepository) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	query := `
		SELECT id, merchant_id, amount, recipient_account, recipient_bank, status, created_at, updated_at
		FROM transactions
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var tx domain.Transaction
	err := row.Scan(
		&tx.ID,
		&tx.MerchantID,
		&tx.Amount,
		&tx.RecipientAccount,
		&tx.RecipientBank,
		&tx.Status,
		&tx.CreatedAt,
		&tx.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}

	return &tx, nil
}

func (r *transactionRepository) UpdateStatus(ctx context.Context, id int64, status domain.TransactionStatus) error {
	query := `UPDATE transactions SET status = $1, updated_at = NOW() WHERE id = $2`
	res, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrTransactionNotFound
	}

	return nil
}
