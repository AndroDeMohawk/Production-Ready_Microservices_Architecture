package assembly_consumer

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
)

type KafkaConsumer interface {
	Consume(ctx context.Context, handler kafka.MessageHandler) error
}

type Service interface {
	HandleShipAssembled(ctx context.Context, event model.ShipAssemblyEvent) error
}
