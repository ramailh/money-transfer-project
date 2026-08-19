package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	httpDelivery "github.com/ramailh/money-transfer-project/internal/delivery/http"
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

	// Initialize Publisher
	publisher := rmqDelivery.NewPublisher(ch, queueName)

	// Initialize UseCase
	transferUC := usecase.NewTransferUseCase(merchantRepo, txRepo, publisher)

	// Initialize HTTP Handler
	handler := httpDelivery.NewTransferHandler(transferUC)

	r := gin.Default()
	r.POST("/transfer", handler.HandleTransfer)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	slog.Info("Starting API server", "addr", ":8080")
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
