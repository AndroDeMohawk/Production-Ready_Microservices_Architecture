package part

import (
	"context"
	"strings"
	"time"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/repository/converter"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/repository/record"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/service/input"
)

func (r *repository) ListForUpdate(ctx context.Context, filter input.PartReservationInput) ([]*model.Part, error) {
	querier := r.getter.DefaultTrOrDB(ctx, r.pool)
	parts := make([]*model.Part, 0, len(filter.UUIDs))
	if len(filter.UUIDs) == 0 {
		return parts, nil
	}

	const query = `
		SELECT uuid, name, description, part_type, price, stock_quantity, reserved, properties, created_at
		FROM parts
		WHERE uuid = ANY($1)
		ORDER BY uuid
		FOR UPDATE`
	rows, err := querier.Query(ctx, query, filter.UUIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var part record.Part
		var partType string
		var createdAt time.Time
		if err := rows.Scan(
			&part.UUID,
			&part.Name,
			&part.Description,
			&partType,
			&part.Price,
			&part.StockQuantity,
			&part.Reserved,
			&part.Properties,
			&createdAt,
		); err != nil {
			return nil, err
		}

		part.PartType = strings.ToUpper(partType)
		part.CreatedAt = createdAt
		converted, err := converter.RecordToModel(&part)
		if err != nil {
			return nil, err
		}
		parts = append(parts, &converted)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(parts) != len(filter.UUIDs) {
		return nil, errs.ErrPartsNotFound
	}
	return parts, nil
}
