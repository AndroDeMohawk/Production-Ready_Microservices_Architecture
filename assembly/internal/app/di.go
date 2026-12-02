package app

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/config"
	orderpaid "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/consumer/order_paid"
	shipassembled "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/producer/ship_assembled"
	assemblyservice "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/service/assembly"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/closer"
	kafkaconsumer "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka/consumer"
	kafkaproducer "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/kafka/producer"
	"github.com/IBM/sarama"
)

type diContainer struct {
	saramaProducer   sarama.SyncProducer
	saramaConsumer   sarama.ConsumerGroup
	platformProducer *kafkaproducer.Producer
	platformConsumer *kafkaconsumer.Consumer

	shipAssembledProducer assemblyservice.Producer
	assemblyService       orderpaid.AssemblyService
	orderPaidConsumer     interface {
		RunConsumers(context.Context) error
	}
}

func (d *diContainer) SaramaProducer() sarama.SyncProducer {
	if d.saramaProducer == nil {
		cfg := sarama.NewConfig()
		cfg.Producer.Return.Successes = true
		cfg.Producer.RequiredAcks = sarama.WaitForAll

		producer, err := sarama.NewSyncProducer(config.AppConfig().Kafka.BrokerList(), cfg)
		if err != nil {
			slog.Error("не удалось создать Kafka producer", "error", err)
			os.Exit(1)
		}

		d.saramaProducer = producer
		closer.Add("Kafka sync producer", func(context.Context) error {
			return producer.Close()
		})
	}
	return d.saramaProducer
}

func (d *diContainer) SaramaConsumer() sarama.ConsumerGroup {
	if d.saramaConsumer == nil {
		cfg := sarama.NewConfig()
		cfg.Version = sarama.V3_0_0_0
		cfg.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{
			sarama.NewBalanceStrategyRoundRobin(),
		}
		cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
		cfg.Consumer.Group.Session.Timeout = 10 * time.Second

		group, err := sarama.NewConsumerGroup(
			config.AppConfig().Kafka.BrokerList(),
			config.AppConfig().OrderPaidConsumer.GroupID(),
			cfg,
		)
		if err != nil {
			slog.Error("не удалось создать Kafka consumer group", "error", err)
			os.Exit(1)
		}

		d.saramaConsumer = group
		closer.Add("Kafka consumer group", func(context.Context) error {
			return group.Close()
		})
	}
	return d.saramaConsumer
}

func (d *diContainer) PlatformProducer() *kafkaproducer.Producer {
	if d.platformProducer == nil {
		d.platformProducer = kafkaproducer.NewProducer(
			d.SaramaProducer(),
			config.AppConfig().ShipAssembledProducer.Topic(),
		)
	}
	return d.platformProducer
}

func (d *diContainer) PlatformConsumer() *kafkaconsumer.Consumer {
	if d.platformConsumer == nil {
		d.platformConsumer = kafkaconsumer.NewConsumer(
			d.SaramaConsumer(),
			[]string{config.AppConfig().OrderPaidConsumer.Topic()},
		)
	}
	return d.platformConsumer
}

func (d *diContainer) ShipAssembledProducer() assemblyservice.Producer {
	if d.shipAssembledProducer == nil {
		d.shipAssembledProducer = shipassembled.NewSProducer(d.PlatformProducer())
	}
	return d.shipAssembledProducer
}

func (d *diContainer) AssemblyService() orderpaid.AssemblyService {
	if d.assemblyService == nil {
		d.assemblyService = assemblyservice.NewService(d.ShipAssembledProducer())
	}
	return d.assemblyService
}

func (d *diContainer) OrderPaidConsumer() interface {
	RunConsumers(context.Context) error
} {
	if d.orderPaidConsumer == nil {
		d.orderPaidConsumer = orderpaid.NewConsumer(d.PlatformConsumer(), d.AssemblyService())
	}
	return d.orderPaidConsumer
}
