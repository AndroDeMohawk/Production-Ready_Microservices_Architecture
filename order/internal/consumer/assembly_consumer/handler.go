package assembly_consumer

import (
	"context"
	"log/slog"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
)

func (c *Consumer) ShipAssembledHandler(ctx context.Context, msg kafka.Message) error {
	event, err := decodeShipAssembled(msg.Value)
	if err != nil {
		slog.ErrorContext(ctx, "не удалось декодировать ShipAssembled", "error", err)
		return nil
	}

	if err := c.service.HandleShipAssembled(ctx, event); err != nil {
		return err
	}
	return nil
}
