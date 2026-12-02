package app

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/config"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/closer"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/platform/pkg/logger"
)

const shutdownTimeout = 10 * time.Second

func New(_ context.Context) *App {
	if _, err := config.Load(config.FetchConfigPath()); err != nil {
		slog.Error("ошибка загрузки конфига", "error", err)
		os.Exit(1)
	}

	logger.Init(config.AppConfig().Logger.LogLevel())

	app := &App{diContainer: &diContainer{}}
	app.diContainer.OrderPaidConsumer()
	return app
}

func (a *App) Run() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	slog.Info("Assembly-сервис запускается", "brokers", config.AppConfig().Kafka.BrokerList())
	done := make(chan error, 1)
	go func() {
		done <- a.diContainer.OrderPaidConsumer().RunConsumers(ctx)
	}()

	consumerStopped := false
	select {
	case err := <-done:
		consumerStopped = true
		if err != nil && ctx.Err() == nil {
			slog.Error("Kafka consumer завершился с ошибкой", "error", err)
		}
		stop()
	case <-ctx.Done():
		slog.Info("получен сигнал завершения, останавливаем AssemblyService")
	}

	stop()
	if !consumerStopped {
		select {
		case err := <-done:
			if err != nil && ctx.Err() == nil {
				slog.Error("Kafka consumer завершился с ошибкой", "error", err)
			}
		case <-time.After(shutdownTimeout):
			slog.Error("таймаут остановки Kafka consumer")
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := closer.CloseAll(shutdownCtx); err != nil {
		slog.Error("ошибка при завершении AssemblyService", "error", err)
		os.Exit(1)
	}
}

type App struct {
	diContainer *diContainer
}
