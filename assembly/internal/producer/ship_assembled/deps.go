package ship_assembled

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
)

type KafkaProducer interface {
	Send(ctx context.Context, msg *kafka.Message) error
}
