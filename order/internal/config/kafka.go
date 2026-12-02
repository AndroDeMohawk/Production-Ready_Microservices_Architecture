package config

type kafkaConfig struct {
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-default:"localhost:9092" env-separator:","`
}

func (c *kafkaConfig) BrokerList() []string { return c.Brokers }
