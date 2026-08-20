# Money Transfer Project

This is a backend service simulating a simplified payment gateway's disbursement system. It is built in Go (Golang) following clean code and SOLID principles.

## Architecture

The project follows a standard Clean Architecture / Domain-Driven Design layout:
- **`cmd/`**: Entry points for the applications (`api` server and `worker` consumer).
- **`internal/`**: Private application code.
  - **`domain/`**: Enterprise logic and entities (Merchant, Transaction, Interfaces).
  - **`usecase/`**: Application business rules (Money transfer logic, processing results).
  - **`repository/`**: Data layer implementations (PostgreSQL).
  - **`delivery/`**: Presenters and controllers (HTTP handlers, RabbitMQ consumers/publishers).
- **`pkg/`**: Public reusable packages (Database, RabbitMQ connection helpers).
- **`scripts/`**: Load testing tools.

## Tech Stack
- **Go 1.25**
- **PostgreSQL**: For storing merchant balances and transaction records with ACID properties.
- **RabbitMQ**: Message broker for asynchronous processing of money transfers.
- **Docker & Docker Compose**: For containerization and easy local setup.

## Concurrency and Race Conditions
- **Balance Deduction**: Balance deductions use an atomic `UPDATE` query (`UPDATE merchants SET balance = balance - $1 WHERE id = $2 AND balance >= $1`). This leverages PostgreSQL's row-level locking to prevent race conditions during concurrent API requests, ensuring the balance never falls below zero.
- **Idempotency**: The worker checks the transaction status before updating. If a transaction is already `SUCCESS` or `FAILED`, it won't process it again.

## Running the Application

1. Make sure you have Docker and Docker Compose installed.
2. Spin up the infrastructure and applications:
   ```bash
   docker-compose up --build -d
   ```
3. The API will be available at `http://localhost:8080`.
4. (Optional) Check the RabbitMQ Management UI at `http://localhost:15672` (user/password).

## Endpoints

### 1. Transfer Money
**POST** `/transfer`

**Request:**
```json
{
  "amount": 100.50,
  "recipient_account": "1234567890",
  "recipient_bank": "BCA"
}
```

**Response (202 Accepted):**
```json
{
  "transaction_id": 1,
  "status": "PENDING"
}
```

## Load Testing
A script is provided to simulate high throughput and test concurrency.

Run the load test:
```bash
go run scripts/load_test.go
```
This spawns 50 concurrent workers, sending 10 requests each, testing if the balance handles concurrent updates properly without going negative.

## Corners Cut & Production Improvements

Due to time constraints, the following corners were cut:
1. **Testing**: Basic unit tests are provided for the `usecase` layer. In production, I would add:
   - Integration tests with a real test DB (e.g., using `testcontainers`).
   - E2E tests simulating the full flow from API to Worker.
   - 100% code coverage.
2. **Observability**: There is basic `log.Printf`. In production:
   - Use structured logging (e.g., `zap` or `logrus`).
   - Add tracing (OpenTelemetry/Jaeger) to trace requests across the API and worker.
   - Add metrics (Prometheus) to track queue lengths, latency, and throughput.
3. **Resilience & Retries**:
   - The worker uses a basic `Nack` if processing fails. In production, we'd use a Dead Letter Queue (DLQ) and exponential backoff retry mechanisms.
   - The API refunds the balance immediately if RabbitMQ publishing fails. This is simple but in production, we could implement the Outbox Pattern to guarantee message delivery even if RabbitMQ is temporarily down.
4. **Configuration Management**: Hardcoded default env vars. In production, we'd use robust config management like `viper` or `envconfig`.
5. **Security & Authentication**: Skipped as per requirements. In production, we would use JWT or API keys and validate the merchant.
6. **Graceful Shutdown**: The API server doesn't implement a graceful shutdown to wait for active requests to finish.

## Assumptions
- Only one merchant is hardcoded (`id=1`) with a `1,000,000` initial balance.
- Rejection or external payment failure results in a balance refund.
