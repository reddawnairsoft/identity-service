package tx

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/member"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

var _ repository.TxManager = (*Manager)(nil)

// Manager runs a unit of work inside a PostgreSQL transaction.
type Manager struct {
	pool *pgxpool.Pool
}

// NewManager builds a transaction manager over a connection pool.
func NewManager(pool *pgxpool.Pool) *Manager {
	return &Manager{pool: pool}
}

// Atomic runs the given work against a roster bound to a single transaction and
// commits only when the work reports success. Everything written along a failed
// path is discarded, so a half-finished operation leaves no trace.
func (m *Manager) Atomic(ctx context.Context, work func(members repository.MemberRepository) error) error {
	transaction, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// Rolling back after a commit is a no-op, so this covers every way out of the
	// function, including a panic, without a second decision point.
	defer func() { _ = transaction.Rollback(ctx) }()

	if err := work(member.NewWithQuerier(sql.New(transaction))); err != nil {
		return err
	}

	if err := transaction.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
