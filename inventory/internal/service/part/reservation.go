package part

import (
	"context"
	"fmt"
	"sort"
	"strings"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/service/input"
	"github.com/google/uuid"
)

func (s *service) ValidateCompatibility(ctx context.Context, ids []string) error {
	parts, err := s.loadParts(ctx, ids)
	if err != nil {
		return err
	}
	values := make([]model.Part, 0, len(parts))
	for _, p := range parts {
		values = append(values, *p)
	}
	if len(values) != len(ids) {
		return errs.ErrPartsNotFound
	}
	return model.NewCompatibilityChecker().Check(values)
}

func (s *service) ReserveParts(ctx context.Context, ids []string) error {
	return s.changeReservation(ctx, ids, true)
}
func (s *service) ReleaseParts(ctx context.Context, ids []string) error {
	return s.changeReservation(ctx, ids, false)
}

func (s *service) loadParts(ctx context.Context, ids []string) ([]*model.Part, error) {
	if len(ids) == 0 {
		return nil, errs.ErrPartsNotFound
	}
	uids := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("ошибка разбора идентификатора детали %q: %w", id, errs.ErrParsingUUID)
		}
		uids = append(uids, parsed)
	}
	return s.repository.List(ctx, input.PartFilter{UUIDs: uids})
}

func (s *service) changeReservation(ctx context.Context, ids []string, reserve bool) error {
	if len(ids) == 0 {
		return errs.ErrPartsNotFound
	}
	const op = "inventory.service.changeReservation"
	uids := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, rawID := range ids {
		id, err := uuid.Parse(rawID)
		if err != nil {
			return fmt.Errorf("%s: %w", op, errs.ErrParsingUUID)
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("%s: деталь %s указана повторно: %w", op, id, errs.ErrInvalidProperties)
		}
		seen[id] = struct{}{}
		uids = append(uids, id)
	}

	return s.txManager.Do(ctx, func(ctx context.Context) error {
		parts, err := s.repository.ListForUpdate(ctx, input.PartReservationInput{UUIDs: uids})
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		requested := make([]string, len(uids))
		for i, id := range uids {
			requested[i] = id.String()
		}
		sort.Strings(requested)
		locked := make([]string, len(parts))
		for i, part := range parts {
			locked[i] = part.UUID().String()
		}
		sort.Strings(locked)
		if strings.Join(requested, ",") != strings.Join(locked, ",") {
			return fmt.Errorf("%s: %w", op, errs.ErrPartsNotFound)
		}
		sort.Slice(parts, func(i, j int) bool { return parts[i].UUID().String() < parts[j].UUID().String() })
		for _, p := range parts {
			if reserve {
				err = p.Reserve()
			} else {
				err = p.Release()
			}
			if err != nil {
				return fmt.Errorf("%s: %w", op, err)
			}
		}
		if err := s.repository.Update(ctx, parts); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return nil
	})
}
