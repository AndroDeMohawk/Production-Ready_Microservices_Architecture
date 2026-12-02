package part

import (
	"context"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/service/input"
	"github.com/google/uuid"
)

func (s *service) CommitParts(ctx context.Context, ids []string) error {
	const op = "inventory.service.CommitParts"
	if len(ids) == 0 {
		return fmt.Errorf("%s: %w", op, errs.ErrPartsNotFound)
	}

	uuids := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, rawID := range ids {
		id, err := uuid.Parse(rawID)
		if err != nil {
			return fmt.Errorf("%s: %w: %w", op, errs.ErrParsingUUID, err)
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("%s: деталь %s указана повторно: %w", op, id, errs.ErrInvalidProperties)
		}
		seen[id] = struct{}{}
		uuids = append(uuids, id)
	}

	return s.txManager.Do(ctx, func(ctx context.Context) error {
		parts, err := s.repository.ListForUpdate(ctx, input.PartReservationInput{UUIDs: uuids})
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		for _, part := range parts {
			if part.StockQuantity() <= 0 || part.Reserved() <= 0 {
				return fmt.Errorf("%s: деталь %s не была зарезервирована или отсутствует: %w", op, part.UUID(), errs.ErrOutOfStock)
			}
		}
		if err := s.repository.CommitParts(ctx, uuids); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return nil
	})

}
