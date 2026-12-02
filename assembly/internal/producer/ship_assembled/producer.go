package ship_assembled

import (
	"context"
	"log/slog"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
	eventsv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/events/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type producer struct {
	assemblyProducer KafkaProducer
}

func NewSProducer(prod KafkaProducer) *producer {
	return &producer{
		assemblyProducer: prod,
	}
}

func (s *producer) ProduceShipAssembled(ctx context.Context, event model.ShipAssemblyEvent) error {
	message := &eventsv1.ShipAssembled{
		EventUuid:    event.EventUUID,
		OrderUuid:    event.OrderUUID,
		UserUuid:     event.UserUUID,
		BuildTimeSec: event.BuildTimeSeconds,
		AssembledAt:  timestamppb.New(event.AssembledAt),
	}

	payload, err := proto.Marshal(message)
	if err != nil {
		slog.ErrorContext(ctx, "не удалось сериализовать ShipAssembled")
		return err
	}
	return s.assemblyProducer.Send(ctx, &kafka.Message{
		Key:   []byte(event.OrderUUID),
		Value: payload,
	})
}
