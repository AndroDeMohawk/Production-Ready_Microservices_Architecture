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
	Update(ctx context.Context, parts []*model.Part) error
}
