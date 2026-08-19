package rabbitmq

import (
	"context"
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/ramailh/money-transfer-project/internal/domain"
)

type TransferMessage struct {
	TransactionID int64 `json:"transaction_id"`
}

type publisher struct {
	channel   *amqp.Channel
	queueName string
}

func NewPublisher(ch *amqp.Channel, queueName string) domain.PaymentGatewayPublisher {
	return &publisher{
		channel:   ch,
		queueName: queueName,
	}
}

func (p *publisher) PublishTransferRequest(ctx context.Context, tx *domain.Transaction) error {
	msg := TransferMessage{
		TransactionID: tx.ID,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	err = p.channel.PublishWithContext(ctx,
		"",          // exchange
		p.queueName, // routing key
		false,       // mandatory
		false,       // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		slog.Error("Failed to publish a message", "error", err)
		return err
	}

	return nil
}
