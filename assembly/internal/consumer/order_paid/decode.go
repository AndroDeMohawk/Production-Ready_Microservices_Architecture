package order_paid

import (
	"fmt"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/model"
	eventsv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/events/v1"
	"google.golang.org/protobuf/proto"
)

func decodeOrderPaid(data []byte) (model.OrderPaidEvent, error) {
	var pb eventsv1.OrderPaid
	if err := proto.Unmarshal(data, &pb); err != nil {
		return model.OrderPaidEvent{}, fmt.Errorf("не удалось десериализовать протобаф: %w", err)
	}
	return model.OrderPaidEvent{
		EventUUID: pb.EventUuid,
		OrderUUID: pb.OrderUuid,
		UserUUID:  pb.UserUuid,
	}, nil
}
