package order

import (
	"context"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/google/uuid"
)

func (s *orderService) HandleShipAssembled(ctx context.Context, event model.ShipAssemblyEvent) error {
	const op = "order.service.handle_ship_assembled"
	id, err := uuid.Parse(event.OrderUUID)
	if err != nil {
		return fmt.Errorf("%s: ошибка парсинга uuid заказа: %w", op, err)
	}

	return s.txManager.Do(ctx, func(ctx context.Context) error {
		order, err := s.repository.GetForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("%s: получить заказ: %w", op, err)
		}

		if order.Status == model.OrderStatusAssembled {
			return nil
		}
		if order.Status != model.OrderStatusPaid {
			return fmt.Errorf("%s: заказ в статусе %q нельзя отметить собранным: %w", op, order.Status, errs.ErrStatusOrderConflict)
		}

		partIDs := []string{
			order.Parts.Hull.UUID.String(),
			order.Parts.Engine.UUID.String(),
		}
		if order.Parts.Shield != nil {
			partIDs = append(partIDs, order.Parts.Shield.UUID.String())
		}
		if order.Parts.Weapon != nil {
			partIDs = append(partIDs, order.Parts.Weapon.UUID.String())
		}

		if err := s.inventoryClient.CommitParts(ctx, partIDs); err != nil {
			return fmt.Errorf("%s: списать детали в InventoryService: %w", op, err)
		}
		if err := s.repository.MarkAssembled(ctx, id); err != nil {
			return fmt.Errorf("%s: обновить статус заказа: %w", op, err)
		}
		return nil
	})
}
