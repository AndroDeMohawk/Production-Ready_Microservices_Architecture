package assembly

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/model"
	"github.com/google/uuid"
)

func (s *service) Assemble(ctx context.Context, event model.OrderPaidEvent) error {
	duration := time.Duration(rand.IntN(11)+5) * time.Second
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		return ctx.Err()
	}
	assembleEvent := model.ShipAssemblyEvent{
		EventUUID:        uuid.NewString(),
		OrderUUID:        event.OrderUUID,
		UserUUID:         event.UserUUID,
		BuildTimeSeconds: int64(duration / time.Second),
		AssembledAt:      time.Now(),
	}
	if err := s.Producer.ProduceShipAssembled(ctx, assembleEvent); err != nil {
		return fmt.Errorf("ошибка сборки корабля: %w", err)
	}
	return nil
}
