package part

import (
	"context"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/google/uuid"
)

func (r *repository) CommitParts(ctx context.Context, uuids []uuid.UUID) error {
	if len(uuids) == 0 {
		return nil
	}

	querier := r.getter.DefaultTrOrDB(ctx, r.pool)
	const query = `
		UPDATE parts
		SET stock_quantity = stock_quantity - 1,
		    reserved = reserved - 1,
		    updated_at = NOW()
		WHERE uuid = ANY($1)
		  AND stock_quantity > 0
		  AND reserved > 0`
	tag, err := querier.Exec(ctx, query, uuids)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(uuids) {
		return errs.ErrOutOfStock
	}
	return nil
}
