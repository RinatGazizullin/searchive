package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

type txContextKey struct{}

type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txContextKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	txCtx := context.WithValue(ctx, txContextKey{}, tx)
	if actor := shared.ActorFromContext(ctx); actor.Authenticated {
		if _, err := tx.Exec(txCtx, "SELECT set_config('app.current_user_id', $1, true)", fmt.Sprintf("%d", actor.UserID)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("set current user id: %w", err)
		}
	}

	if err := fn(txCtx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func ExecutorFromContext(ctx context.Context, pool *pgxpool.Pool) db.DBTX {
	if tx, ok := ctx.Value(txContextKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}

func QueriesFromContext(ctx context.Context, pool *pgxpool.Pool) *db.Queries {
	return db.New(ExecutorFromContext(ctx, pool))
}
