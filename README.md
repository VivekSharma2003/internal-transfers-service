## Internal Transfers Service

This Go application provides a minimal internal transfers system exposing HTTP endpoints to create accounts, query balances, and submit transactions between accounts. A Postgres database is used to store account state and an append-only transaction log.

### Requirements

- Go 1.22 or later
- Postgres 13+ (any recent version should work)

### Configuration

The service is configured via environment variables:

- **DATABASE_URL**: Postgres connection string (for example: `postgres://user:password@localhost:5432/transfers?sslmode=disable`)
- **PORT**: HTTP port to listen on (default: `8080`)

### Database Setup

1. Create a Postgres database (example using `psql`):

   ```bash
   createdb transfers
   ```

2. Apply the initial schema:

   ```bash
   psql "$DATABASE_URL" -f migrations/001_init.sql
   ```

   Make sure `DATABASE_URL` points at the database you created.

### Running the Application

1. Install dependencies and generate `go.sum`:

   ```bash
   go mod tidy
   ```

2. Run the HTTP server:

   ```bash
   DATABASE_URL="postgres://user:password@localhost:5432/transfers?sslmode=disable" \
   PORT=8080 \
   go run ./cmd/server
   ```

The server will listen on `http://localhost:8080` by default.

### HTTP API

All payloads are JSON.

#### Create Account

- **Endpoint**: `POST /accounts`
- **Request body**:

  ```json
  {
    "account_id": 123,
    "initial_balance": "100.23344"
  }
  ```

- **Response**:
  - `201 Created` on success with empty body
  - `400` for invalid input
  - `500` for server/database errors

#### Get Account Balance

- **Endpoint**: `GET /accounts/{account_id}`
- **Example**: `GET /accounts/123`
- **Response body** (200 OK):

  ```json
  {
    "account_id": 123,
    "balance": "100.23344"
  }
  ```

- Error responses:
  - `400` when the `account_id` path parameter is invalid
  - `404` when the account does not exist
  - `500` for server/database errors

#### Submit Transaction

- **Endpoint**: `POST /transactions`
- **Request body**:

  ```json
  {
    "source_account_id": 123,
    "destination_account_id": 456,
    "amount": "100.12345"
  }
  ```

- **Response**:
  - `201 Created` on success with empty body
  - `400` for invalid input (missing fields, non-positive IDs, invalid amount format)
  - `404` if either source or destination account does not exist
  - `422` if the source account has insufficient funds
  - `500` for server/database errors

### Error Handling and Data Integrity

- Transfers are executed inside a single database transaction with `SERIALIZABLE` isolation.
- Source and destination accounts are locked using `SELECT ... FOR UPDATE` to prevent race conditions.
- The system validates:
  - Non-negative, properly formatted decimal amounts with up to 5 fractional digits.
  - Positive account IDs.
  - Sufficient balance on the source account before debiting.

### Assumptions

- All accounts use the same currency.
- Balances are stored as 64-bit integers representing the amount scaled by 10^5 (fixed 5 decimal places).
- There is no authentication or authorization.
- No overdrafts are allowed: transactions fail when the source balance would be negative.
- The service is single-tenant and uses one Postgres database instance.

### Project Structure

The repository is organised into a small, layered structure:

- `cmd/server`: application entrypoint and HTTP server bootstrap.
- `internal/config`: configuration loading (environment variables such as `DATABASE_URL`, `PORT`).
- `internal/db`: data access layer and transactional transfer logic using PostgreSQL.
- `internal/domain`: domain types and logic (for example, money parsing/formatting) plus unit tests.
- `internal/http`: HTTP routing and handlers for accounts and transactions.
- `migrations`: SQL migrations that create the `accounts` and `transactions` tables.

### Testing

Basic unit tests are provided for the money parsing/formatting logic:

```bash
go test ./...
```


