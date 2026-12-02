package order

import (
	"context"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/google/uuid"
)

func (s *orderService) Cancel(ctx context.Context, orderUUID uuid.UUID) error {
	const op = "order.service.cancel"
	return s.txManager.Do(ctx, func(ctx context.Context) error {
		order, err := s.repository.GetForUpdate(ctx, orderUUID)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		if order.Status == model.OrderStatusPaid || order.Status == model.OrderStatusAssembled {
			return errs.ErrOrderAlreadyPaid
		}
		if order.Status == model.OrderStatusCancelled {
			return errs.ErrOrderCancelled
		}

		partIDs := []string{order.Parts.Hull.UUID.String(), order.Parts.Engine.UUID.String()}
		if order.Parts.Shield != nil {
			partIDs = append(partIDs, order.Parts.Shield.UUID.String())
		}
		if order.Parts.Weapon != nil {
			partIDs = append(partIDs, order.Parts.Weapon.UUID.String())
		}
		if err := s.inventoryClient.ReleaseParts(ctx, partIDs); err != nil {
			return fmt.Errorf("%s: освободить детали: %w", op, err)
		}
		if err := s.repository.Cancel(ctx, orderUUID); err != nil {
			return fmt.Errorf("%s: отменить заказ: %w", op, err)
		}
		return nil
	})
}
