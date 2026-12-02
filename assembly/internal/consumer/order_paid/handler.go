package order_paid

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka"
)

func (c *consumer) OrderPaidHandler(ctx context.Context, msg kafka.Message) error {
	orderEvent, err := decodeOrderPaid(msg.Value)
	if err != nil {
		slog.ErrorContext(ctx, "ошибка десериализации сообщения кафка")
		return nil
	}
	if err := c.assemblyService.Assemble(ctx, orderEvent); err != nil {
		return fmt.Errorf("ошибка сборки корабля: %w", err)
	}
	return nil
}
