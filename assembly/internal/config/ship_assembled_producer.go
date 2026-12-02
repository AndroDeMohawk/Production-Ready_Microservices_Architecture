package config

type shipAssembledProducerConfig struct {
	TopicName string `yaml:"topic" env:"SHIP_ASSEMBLED_TOPIC" env-default:"assembly.ship-assembled"`
}

func (c *shipAssembledProducerConfig) Topic() string {
	return c.TopicName
}
