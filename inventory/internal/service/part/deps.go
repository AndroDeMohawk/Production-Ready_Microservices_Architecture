package part

import (
	"context"

	"github.com/google/uuid"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/service/input"
)

type Repository interface {
	Get(ctx context.Context, id uuid.UUID) (*model.Part, error)
	List(ctx context.Context, filter input.PartFilter) ([]*model.Part, error)
	ListForUpdate(ctx context.Context, filter input.PartReservationInput) ([]*model.Part, error)
	Update(ctx context.Context, parts []*model.Part) error
	CommitParts(ctx context.Context, uuids []uuid.UUID) error
}

type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
