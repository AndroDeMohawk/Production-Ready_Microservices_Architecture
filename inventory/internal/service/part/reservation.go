package part

import (
	"context"
	"fmt"
	"sort"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/service/input"
	"github.com/google/uuid"
)

func (s *Service) ValidateCompatibility(ctx context.Context, ids []string) error {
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

func (s *Service) ReserveParts(ctx context.Context, ids []string) error {
	return s.changeReservation(ctx, ids, true)
}
func (s *Service) ReleaseParts(ctx context.Context, ids []string) error {
	return s.changeReservation(ctx, ids, false)
}

func (s *Service) loadParts(ctx context.Context, ids []string) ([]*model.Part, error) {
	if len(ids) == 0 {
		return nil, errs.ErrPartsNotFound
	}
	uids := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("ошибка разбора идентификатора детали: %w", errs.ErrParsingUUID)
		}
		uids = append(uids, parsed)
	}
	return s.repository.List(ctx, input.PartFilter{UUIDs: uids})
}

func (s *Service) changeReservation(ctx context.Context, ids []string, reserve bool) error {
	if len(ids) == 0 {
		return errs.ErrPartsNotFound
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return fmt.Errorf("деталь %s указана повторно: %w", id, errs.ErrInvalidProperties)
		}
		seen[id] = struct{}{}
	}
	parts, err := s.loadParts(ctx, ids)
	if err != nil {
		return err
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].UUID().String() < parts[j].UUID().String() })
	for _, p := range parts {
		if reserve {
			err = p.Reserve()
		} else {
			err = p.Release()
		}
		if err != nil {
			return err
		}
	}
	if len(parts) != len(ids) {
		return errs.ErrPartsNotFound
	}
	return s.repository.Update(ctx, parts)
}
