package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/ramailh/money-transfer-project/internal/domain"
)

type TransferRequest struct {
	MerchantID       int64   `json:"merchant_id"`
	Amount           float64 `json:"amount"`
	RecipientAccount string  `json:"recipient_account"`
	RecipientBank    string  `json:"recipient_bank"`
}

type TransferResponse struct {
	TransactionID int64                    `json:"transaction_id"`
	Status        domain.TransactionStatus `json:"status"`
}

type TransferUseCase interface {
	Transfer(ctx context.Context, req TransferRequest) (*TransferResponse, error)
	ProcessTransferResult(ctx context.Context, transactionID int64, success bool) error
}

type transferUseCase struct {
	merchantRepo domain.MerchantRepository
	txRepo       domain.TransactionRepository
	publisher    domain.PaymentGatewayPublisher
}

func NewTransferUseCase(mr domain.MerchantRepository, tr domain.TransactionRepository, pub domain.PaymentGatewayPublisher) TransferUseCase {
	return &transferUseCase{
		merchantRepo: mr,
		txRepo:       tr,
		publisher:    pub,
	}
}

func (u *transferUseCase) Transfer(ctx context.Context, req TransferRequest) (*TransferResponse, error) {
	if req.Amount <= 0 {
		return nil, domain.ErrInternal // Could be ErrInvalidAmount
	}

	// 1. Deduct balance with serialization guarantees (handled in repository via atomic UPDATE or FOR UPDATE)
	err := u.merchantRepo.DeductBalance(ctx, req.MerchantID, req.Amount)
	if err != nil {
		return nil, err
	}

	// 2. Create Transaction record
	tx := &domain.Transaction{
		MerchantID:       req.MerchantID,
		Amount:           req.Amount,
		RecipientAccount: req.RecipientAccount,
		RecipientBank:    req.RecipientBank,
		Status:           domain.StatusPending,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	err = u.txRepo.Create(ctx, tx)
	if err != nil {
		// Rollback balance if transaction record creation fails
		_ = u.merchantRepo.AddBalance(context.Background(), req.MerchantID, req.Amount)
		return nil, err
	}

	// 3. Publish message to message broker for background processing
	err = u.publisher.PublishTransferRequest(ctx, tx)
	if err != nil {
		// If publishing fails, rollback the transaction and balance
		_ = u.merchantRepo.AddBalance(context.Background(), req.MerchantID, req.Amount)
		_ = u.txRepo.UpdateStatus(context.Background(), tx.ID, domain.StatusFailed)
		return nil, err
	}

	return &TransferResponse{
		TransactionID: tx.ID,
		Status:        tx.Status,
	}, nil
}

func (u *transferUseCase) ProcessTransferResult(ctx context.Context, transactionID int64, success bool) error {
	tx, err := u.txRepo.GetByID(ctx, transactionID)
	if err != nil {
		return err
	}

	if tx.Status != domain.StatusPending {
		slog.Info("Transaction already processed", "transaction_id", tx.ID, "status", tx.Status)
		return nil // Idempotency
	}

	status := domain.StatusFailed
	if success {
		status = domain.StatusSuccess
	}

	err = u.txRepo.UpdateStatus(ctx, transactionID, status)
	if err != nil {
		return err
	}

	// Roll back the balance if the transfer fails
	if !success {
		err = u.merchantRepo.AddBalance(ctx, tx.MerchantID, tx.Amount)
		if err != nil {
			// In a real production system, this could go into a dead letter queue or alert a human.
			slog.Error("CRITICAL: Failed to rollback balance", "transaction_id", tx.ID, "merchant_id", tx.MerchantID, "amount", tx.Amount, "error", err)
			return err
		}
	}

	return nil
}
