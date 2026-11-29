package part

import (
	"context"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/service/input"
	"github.com/google/uuid"
)

func (s *Service) List(ctx context.Context, in input.ListPartsInput) ([]*model.Part, error) {
	const op = "inventory.service.list"
	uuids := make([]uuid.UUID, 0, len(in.IDs))
	for _, id := range in.IDs {
		newId, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("%s %w", op, errs.ErrParsingUUID)
		}
		uuids = append(uuids, newId)
	}
	parts, err := s.repository.List(ctx, input.PartFilter{UUIDs: uuids, PartType: in.PartType})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return parts, nil
}
