package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type config struct {
	Kafka                 kafkaConfig                 `yaml:"kafka"`
	Logger                loggerConfig                `yaml:"logger"`
	OrderPaidConsumer     orderPaidConsumerConfig     `yaml:"order-paid-consumer"`
	ShipAssembledProducer shipAssembledProducerConfig `yaml:"ship-assembled-producer"`
}

var appConfig *config

func AppConfig() *config { return appConfig }

func Load(path string) (*config, error) {
	var cfg config
	if path != "" {
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			return nil, fmt.Errorf("load config from %s: %w", path, err)
		}
	}
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("load config from environment: %w", err)
	}
	appConfig = &cfg
	return appConfig, nil
}

const defaultConfigPath = "config/dev.config.yaml"

func FetchConfigPath() string {
	var path string
	flag.StringVar(&path, "config", "", "path to YAML config")
	flag.Parse()
	if path != "" {
		return path
	}
	if path = os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}
	return defaultConfigPath
}
