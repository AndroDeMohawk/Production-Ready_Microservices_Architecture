package assembly_consumer

import (
	"fmt"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	eventsv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/events/v1"
	"google.golang.org/protobuf/proto"
)

func decodeShipAssembled(data []byte) (model.ShipAssemblyEvent, error) {
	var pb eventsv1.ShipAssembled
	if err := proto.Unmarshal(data, &pb); err != nil {
		return model.ShipAssemblyEvent{}, fmt.Errorf("не удалось десериализовать протобаф: %w", err)
	}
	return model.ShipAssemblyEvent{
		EventUUID:        pb.EventUuid,
		OrderUUID:        pb.OrderUuid,
		UserUUID:         pb.UserUuid,
		BuildTimeSeconds: pb.BuildTimeSec,
		AssembledAt:      pb.GetAssembledAt().AsTime(),
	}, nil
}
