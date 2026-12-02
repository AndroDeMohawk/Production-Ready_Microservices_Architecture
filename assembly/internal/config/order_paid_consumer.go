package config

type orderPaidConsumerConfig struct {
	TopicName     string `yaml:"topic" env:"ORDER_PAID_TOPIC" env-default:"order.paid"`
	ConsumerGroup string `yaml:"consumer-group" env:"ORDER_PAID_CONSUMER_GROUP" env-default:"assembly-service"`
}

func (c *orderPaidConsumerConfig) Topic() string {
	return c.TopicName
}
func (c *orderPaidConsumerConfig) GroupID() string {
	return c.ConsumerGroup
}
