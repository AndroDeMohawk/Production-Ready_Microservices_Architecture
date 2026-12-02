package order

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/service/input"
	"github.com/google/uuid"
)

type Repository interface {
	Get(ctx context.Context, id uuid.UUID) (*model.Order, error)
	GetForUpdate(ctx context.Context, id uuid.UUID) (*model.Order, error)
	Create(ctx context.Context, in model.CreateOrder) (*model.Order, error)
	Pay(ctx context.Context, orderID uuid.UUID, txUUID uuid.UUID) error
	Cancel(ctx context.Context, orderID uuid.UUID) error
	MarkAssembled(ctx context.Context, orderID uuid.UUID) error
}
type InventoryClient interface {
	GetPart(ctx context.Context, partID string) (*model.Part, error)
	ListParts(ctx context.Context, partType model.PartType, uuids []string) ([]*model.Part, error)
	ValidateCompatibility(ctx context.Context, hull, engine string, shield, weapon *string) error
	ReserveParts(ctx context.Context, uuids []string) error
	ReleaseParts(ctx context.Context, uuids []string) error
	CommitParts(ctx context.Context, IDs []string) error
}
type PaymentClient interface {
	Pay(ctx context.Context, orderID uuid.UUID) (uuid.UUID, error)
}
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type OrderPaidProducer interface {
	SendOrderPaid(ctx context.Context, order model.OrderPaidEvent) error
}

type OrderService interface {
	apiService
	HandleShipAssembled(ctx context.Context, event model.ShipAssemblyEvent) error
}

type apiService interface {
	Create(ctx context.Context, in input.CreateOrder) (*model.Order, error)
	Pay(ctx context.Context, orderID uuid.UUID) (*model.Order, error)
	Cancel(ctx context.Context, orderID uuid.UUID) error
	Get(ctx context.Context, orderUUID uuid.UUID) (*model.Order, error)
}
