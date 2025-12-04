package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Account represents an account record in the database.
type Account struct {
	ID           int64
	BalanceCents int64
}

// Repository provides methods for interacting with accounts and transactions.
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new Repository backed by the given Postgres connection string.
func NewRepository(ctx context.Context, dsn string) (*Repository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return &Repository{db: db}, nil
}

// Close closes the underlying database connection.
func (r *Repository) Close() error {
	return r.db.Close()
}

// CreateAccount inserts a new account with the given ID and initial balance.
func (r *Repository) CreateAccount(ctx context.Context, id int64, balanceCents int64) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO accounts (id, balance_cents) VALUES ($1, $2)`,
		id, balanceCents,
	)
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

// GetAccount retrieves an account by ID.
func (r *Repository) GetAccount(ctx context.Context, id int64) (*Account, error) {
	var acc Account
	err := r.db.QueryRowContext(ctx,
		`SELECT id, balance_cents FROM accounts WHERE id = $1`,
		id,
	).Scan(&acc.ID, &acc.BalanceCents)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get account: %w", err)
	}
	return &acc, nil
}

// Transfer performs an atomic transfer between two accounts.
// It ensures:
//   - both accounts exist
//   - the source account has sufficient balance
//   - balances are updated consistently
//   - a transaction log row is inserted
func (r *Repository) Transfer(ctx context.Context, sourceID, destID int64, amountCents int64) error {
	if sourceID == destID {
		return fmt.Errorf("source and destination accounts must differ")
	}
	if amountCents <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var srcBalance int64
	if err := tx.QueryRowContext(ctx,
		`SELECT balance_cents FROM accounts WHERE id = $1 FOR UPDATE`,
		sourceID,
	).Scan(&srcBalance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("source account not found")
		}
		return fmt.Errorf("load source account: %w", err)
	}

	var dstBalance int64
	if err := tx.QueryRowContext(ctx,
		`SELECT balance_cents FROM accounts WHERE id = $1 FOR UPDATE`,
		destID,
	).Scan(&dstBalance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("destination account not found")
		}
		return fmt.Errorf("load destination account: %w", err)
	}

	if srcBalance < amountCents {
		return fmt.Errorf("insufficient funds")
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET balance_cents = balance_cents - $1 WHERE id = $2`,
		amountCents, sourceID,
	); err != nil {
		return fmt.Errorf("debit source: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET balance_cents = balance_cents + $1 WHERE id = $2`,
		amountCents, destID,
	); err != nil {
		return fmt.Errorf("credit destination: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO transactions (source_account_id, destination_account_id, amount_cents, created_at)
		 VALUES ($1, $2, $3, NOW())`,
		sourceID, destID, amountCents,
	); err != nil {
		return fmt.Errorf("insert transaction log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}


