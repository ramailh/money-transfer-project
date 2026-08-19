package rabbitmq

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/ramailh/money-transfer-project/internal/usecase"
)

type Consumer struct {
	channel   *amqp.Channel
	queueName string
	usecase   usecase.TransferUseCase
}

func NewConsumer(ch *amqp.Channel, queueName string, uc usecase.TransferUseCase) *Consumer {
	return &Consumer{
		channel:   ch,
		queueName: queueName,
		usecase:   uc,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	msgs, err := c.channel.Consume(
		c.queueName, // queue
		"",          // consumer
		false,       // auto-ack
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		return err
	}

	go func() {
		for d := range msgs {
			var msg TransferMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				slog.Error("Error unmarshaling message", "error", err)
				d.Reject(false) // Dead letter
				continue
			}

			slog.Info("Worker received transfer request", "transaction_id", msg.TransactionID)

			// Simulate external provider delay (e.g., 500ms - 2000ms)
			delay := time.Duration(rand.Intn(1500)+500) * time.Millisecond
			time.Sleep(delay)

			// Simulate response (e.g., 90% success)
			success := rand.Float32() < 0.9

			err := c.usecase.ProcessTransferResult(context.Background(), msg.TransactionID, success)
			if err != nil {
				slog.Error("Failed to process transfer result", "transaction_id", msg.TransactionID, "error", err)
				// For a robust system we might want to requeue if it's a transient error.
				d.Nack(false, true) // requeue
				continue
			}

			d.Ack(false)
			slog.Info("Successfully processed transfer request", "transaction_id", msg.TransactionID, "success", success)
		}
	}()

	return nil
}
