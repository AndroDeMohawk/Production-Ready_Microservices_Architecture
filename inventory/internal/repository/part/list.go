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

func (r *repository) List(ctx context.Context, filter input.PartFilter) ([]*model.Part, error) {
	parts := make([]*model.Part, 0)
	querier := r.getter.DefaultTrOrDB(ctx, r.pool)
	query := `SELECT uuid,name,description,part_type,price,stock_quantity,reserved,properties,created_at FROM parts`
	args := make([]any, 0, 1)
	if len(filter.UUIDs) > 0 {
		query += ` WHERE uuid = ANY($1)`
		ids := make([]string, 0, len(filter.UUIDs))
		for _, id := range filter.UUIDs {
			ids = append(ids, id.String())
		}
		args = append(args, ids)
	} else if filter.PartType != model.PartTypeUnspecified {
		query += ` WHERE part_type = $1`
		args = append(args, string(filter.PartType))
	}
	rows, err := querier.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var part record.Part
		var partType string
		var createdAt time.Time
		err := rows.Scan(
			&part.UUID,
			&part.Name,
			&part.Description,
			&partType,
			&part.Price,
			&part.StockQuantity,
			&part.Reserved,
			&part.Properties,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}
		part.PartType = strings.ToUpper(partType)
		part.CreatedAt = createdAt

		convPart, err := converter.RecordToModel(&part)
		if err != nil {
			return nil, err
		}
		parts = append(parts, &convPart)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(filter.UUIDs) > 0 && len(parts) < len(filter.UUIDs) {
		return nil, errs.ErrPartsNotFound
	}
	return parts, nil
}
