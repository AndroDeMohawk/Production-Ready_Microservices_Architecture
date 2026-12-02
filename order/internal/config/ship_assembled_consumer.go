package config

type shipAssembledConsumerConfig struct {
	TopicName     string `yaml:"topic" env:"SHIP_ASSEMBLED_TOPIC" env-default:"assembly.ship-assembled"`
	ConsumerGroup string `yaml:"consumer-group" env:"SHIP_ASSEMBLED_CONSUMER_GROUP" env-default:"order-service"`
}

func (c *shipAssembledConsumerConfig) Topic() string { return c.TopicName }

func (c *shipAssembledConsumerConfig) GroupID() string { return c.ConsumerGroup }
