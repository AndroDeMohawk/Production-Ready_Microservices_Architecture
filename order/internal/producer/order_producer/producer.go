package order_producer

import (
	"context"
	"fmt"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
	kafkaProducer "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka/producer"
	eventsv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/events/v1"
	"google.golang.org/protobuf/proto"
)

type Producer struct {
	producer *kafkaProducer.Producer
}

func New(producer *kafkaProducer.Producer) *Producer {
	return &Producer{producer: producer}
}

func (p *Producer) SendOrderPaid(ctx context.Context, order model.OrderPaidEvent) error {
	message := &eventsv1.OrderPaid{
		EventUuid: order.EventUUID,
		OrderUuid: order.OrderUUID,
		UserUuid:  order.UserUUID,
	}

	data, err := proto.Marshal(message)
	if err != nil {
		return fmt.Errorf("не удалось сериализовать OrderPaid: %w", err)
	}
	return p.producer.Send(ctx, &kafka.Message{
		Key:   []byte(order.OrderUUID),
		Value: data,
	})
}
