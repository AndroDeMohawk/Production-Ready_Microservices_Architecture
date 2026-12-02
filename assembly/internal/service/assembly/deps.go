package assembly

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/model"
)

type Producer interface {
	ProduceShipAssembled(ctx context.Context, event model.ShipAssemblyEvent) error
}
