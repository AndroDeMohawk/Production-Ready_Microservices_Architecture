package order_paid

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
)

type KafkaConsumer interface {
	Consume(ctx context.Context, msg kafka.MessageHandler) error
}

type AssemblyService interface {
	Assemble(ctx context.Context, event model.OrderPaidEvent) error
}
