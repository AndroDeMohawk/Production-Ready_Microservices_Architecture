package assembly_consumer

import "context"

type Consumer struct {
	ShipAssembledConsumer KafkaConsumer
	service               Service
}

func NewConsumer(cons KafkaConsumer, service Service) *Consumer {
	return &Consumer{
		ShipAssembledConsumer: cons,
		service:               service,
	}
}

func (c *Consumer) RunConsumer(ctx context.Context) error {
	return c.ShipAssembledConsumer.Consume(ctx, c.ShipAssembledHandler)
}
