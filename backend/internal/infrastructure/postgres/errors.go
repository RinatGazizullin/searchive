package postgres

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ProtosKey/searchive/backend/internal/domain/shared"
)

func MapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return shared.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "P0002":
		return fmt.Errorf("%w: %s", shared.ErrNotFound, pgErr.Message)
	case "23505":
		return fmt.Errorf("%w: %s", shared.ErrConflict, pgErr.ConstraintName)
	case "23503":
		return fmt.Errorf("%w: %s", shared.ErrNotFound, pgErr.ConstraintName)
	case "23514", "22P02":
		return &shared.ValidationError{Message: pgErr.Message}
	case "P0001":
		msg := strings.ToLower(pgErr.Message)
		switch {
		case strings.Contains(msg, "quota exceeded"):
			return fmt.Errorf("%w: %s", shared.ErrQuotaExceeded, pgErr.Message)
		case strings.Contains(msg, "already locked"):
			return fmt.Errorf("%w: %s", shared.ErrFileLocked, pgErr.Message)
		case strings.Contains(msg, "cycle detected"):
			return fmt.Errorf("%w: %s", shared.ErrHierarchyCycle, pgErr.Message)
		case strings.Contains(msg, "trashed"):
			return fmt.Errorf("%w: %s", shared.ErrFileTrashed, pgErr.Message)
		default:
			return &shared.ValidationError{Message: pgErr.Message}
		}
	default:
		return err
	}
}
