package part

import (
	"context"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"
	"github.com/google/uuid"
)

func (r *repository) Update(ctx context.Context, parts []*model.Part) error {
	querier := r.getter.DefaultTrOrDB(ctx, r.pool)
	ids := make([]uuid.UUID, 0, len(parts))
	reserved := make([]int32, 0, len(parts))
	for _, part := range parts {
		if err := part.ValidateReservation(); err != nil {
			return err
		}
		ids = append(ids, part.UUID())
		reserved = append(reserved, int32(part.Reserved()))
	}
	if len(parts) == 0 {
		return nil
	}
	const query = `UPDATE parts AS p SET reserved = changes.reserved, updated_at = NOW() FROM unnest($1::uuid[], $2::int[]) AS changes(uuid, reserved) WHERE p.uuid = changes.uuid`
	tag, err := querier.Exec(ctx, query, ids, reserved)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(parts) {
		return errs.ErrPartsNotFound
	}
	return nil
}
