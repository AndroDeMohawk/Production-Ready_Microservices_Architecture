package order_paid

import (
	"context"
	"log/slog"
)

type consumer struct {
	orderConsumer   KafkaConsumer
	assemblyService AssemblyService
}

func NewConsumer(cons KafkaConsumer, assemblyService AssemblyService) *consumer {
	return &consumer{
		orderConsumer:   cons,
		assemblyService: assemblyService,
	}
}

func (c *consumer) RunConsumers(ctx context.Context) error {
	slog.InfoContext(ctx, "запуск консюмера на чтение orderPaid events")
	return c.orderConsumer.Consume(ctx, c.OrderPaidHandler)
}
