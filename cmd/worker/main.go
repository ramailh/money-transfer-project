package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	rmqDelivery "github.com/ramailh/money-transfer-project/internal/delivery/messaging/rabbitmq"
	"github.com/ramailh/money-transfer-project/internal/repository/postgres"
	"github.com/ramailh/money-transfer-project/internal/usecase"
	"github.com/ramailh/money-transfer-project/pkg/database"
	"github.com/ramailh/money-transfer-project/pkg/logger"
	"github.com/ramailh/money-transfer-project/pkg/rabbitmq"
)

func main() {
	logger.SetupLogger()

	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		slog.Error("DB_DSN environment variable is required")
		os.Exit(1)
	}

	rmqURL := os.Getenv("RMQ_URL")
	if rmqURL == "" {
		slog.Error("RMQ_URL environment variable is required")
		os.Exit(1)
	}

	// Connect to Database
	db, err := database.ConnectPostgres(dbDSN)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Connect to RabbitMQ
	conn, err := rabbitmq.ConnectRabbitMQ(rmqURL)
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		slog.Error("Failed to open a channel", "error", err)
		os.Exit(1)
	}
	defer ch.Close()

	queueName := "transfer_queue"
	_, err = ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		slog.Error("Failed to declare a queue", "error", err)
		os.Exit(1)
	}

	// Initialize Repositories
	merchantRepo := postgres.NewMerchantRepository(db)
	txRepo := postgres.NewTransactionRepository(db)

	publisher := rmqDelivery.NewPublisher(ch, queueName)
	transferUC := usecase.NewTransferUseCase(merchantRepo, txRepo, publisher)
	consumer := rmqDelivery.NewConsumer(ch, queueName, transferUC)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := consumer.Start(ctx); err != nil {
		slog.Error("Failed to start consumer", "error", err)
		os.Exit(1)
	}

	slog.Info("Worker started. Waiting for messages...")

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down worker...")
}
