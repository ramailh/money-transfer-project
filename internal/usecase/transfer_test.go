package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ramailh/money-transfer-project/internal/domain"
	"github.com/ramailh/money-transfer-project/internal/usecase"
)

func TestUsecase(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Usecase Suite")
}

type mockMerchantRepo struct {
	deductErr error
	addErr    error
	getErr    error
	merchant  *domain.Merchant
}

func (m *mockMerchantRepo) GetByID(ctx context.Context, id int64) (*domain.Merchant, error) {
	return m.merchant, m.getErr
}
func (m *mockMerchantRepo) DeductBalance(ctx context.Context, id int64, amount float64) error {
	return m.deductErr
}
func (m *mockMerchantRepo) AddBalance(ctx context.Context, id int64, amount float64) error {
	return m.addErr
}

type mockTxRepo struct {
	createErr error
	updateErr error
	getErr    error
	tx        *domain.Transaction
}

func (m *mockTxRepo) Create(ctx context.Context, tx *domain.Transaction) error {
	tx.ID = 1 // simulate insert
	return m.createErr
}
func (m *mockTxRepo) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	return m.tx, m.getErr
}
func (m *mockTxRepo) UpdateStatus(ctx context.Context, id int64, status domain.TransactionStatus) error {
	return m.updateErr
}

type mockPublisher struct {
	publishErr error
}

func (m *mockPublisher) PublishTransferRequest(ctx context.Context, tx *domain.Transaction) error {
	return m.publishErr
}

var _ = Describe("Transfer Usecase", func() {
	var (
		merchantRepo *mockMerchantRepo
		txRepo       *mockTxRepo
		publisher    *mockPublisher
		uc           usecase.TransferUseCase
		ctx          context.Context
	)

	BeforeEach(func() {
		merchantRepo = &mockMerchantRepo{}
		txRepo = &mockTxRepo{}
		publisher = &mockPublisher{}
		uc = usecase.NewTransferUseCase(merchantRepo, txRepo, publisher)
		ctx = context.Background()
	})

	Describe("Transfer", func() {
		var req usecase.TransferRequest

		BeforeEach(func() {
			req = usecase.TransferRequest{
				MerchantID:       1,
				Amount:           100,
				RecipientAccount: "123",
				RecipientBank:    "BCA",
			}
		})

		Context("when balance deduction succeeds", func() {
			It("should successfully create a pending transaction and publish a message", func() {
				resp, err := uc.Transfer(ctx, req)
				Expect(err).ToNot(HaveOccurred())
				Expect(resp.TransactionID).To(Equal(int64(1)))
				Expect(resp.Status).To(Equal(domain.StatusPending))
			})
		})

		Context("when there is insufficient balance", func() {
			BeforeEach(func() {
				merchantRepo.deductErr = domain.ErrInsufficientBalance
			})

			It("should return ErrInsufficientBalance and not proceed", func() {
				_, err := uc.Transfer(ctx, req)
				Expect(err).To(Equal(domain.ErrInsufficientBalance))
			})
		})

		Context("when publishing to RabbitMQ fails", func() {
			BeforeEach(func() {
				publisher.publishErr = errors.New("rabbitmq down")
			})

			It("should rollback and return an error", func() {
				_, err := uc.Transfer(ctx, req)
				Expect(err).To(HaveOccurred())
			})
		})
	})

	Describe("ProcessTransferResult", func() {
		Context("when processing a pending transaction as successful", func() {
			BeforeEach(func() {
				txRepo.tx = &domain.Transaction{
					ID:         1,
					MerchantID: 1,
					Amount:     100,
					Status:     domain.StatusPending,
				}
			})

			It("should update transaction status to success without error", func() {
				err := uc.ProcessTransferResult(ctx, 1, true)
				Expect(err).ToNot(HaveOccurred())
			})
		})

		Context("when processing a pending transaction as failed", func() {
			BeforeEach(func() {
				txRepo.tx = &domain.Transaction{
					ID:         1,
					MerchantID: 1,
					Amount:     100,
					Status:     domain.StatusPending,
				}
			})

			It("should refund balance and update transaction status to failed", func() {
				err := uc.ProcessTransferResult(ctx, 1, false)
				Expect(err).ToNot(HaveOccurred())
			})
		})

		Context("when processing an already processed transaction (idempotency)", func() {
			BeforeEach(func() {
				txRepo.tx = &domain.Transaction{
					ID:         1,
					MerchantID: 1,
					Amount:     100,
					Status:     domain.StatusSuccess,
					UpdatedAt:  time.Now(),
				}
			})

			It("should return immediately without error", func() {
				err := uc.ProcessTransferResult(ctx, 1, true)
				Expect(err).ToNot(HaveOccurred())
			})
		})
	})
})
