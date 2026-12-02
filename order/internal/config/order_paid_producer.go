package config

type orderPaidProducerConfig struct {
	TopicName string `yaml:"topic" env:"ORDER_PAID_TOPIC" env-default:"order.paid"`
}

func (c *orderPaidProducerConfig) Topic() string { return c.TopicName }
