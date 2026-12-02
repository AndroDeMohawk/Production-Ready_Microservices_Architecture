package order

import (
	"context"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/go-faster/errors"
	"github.com/google/uuid"
)

func (s *orderService) Pay(ctx context.Context, orderID uuid.UUID) (*model.Order, error) {
	const op = "order.service.pay"
	var stored *model.Order

	if err := s.txManager.Do(ctx, func(ctx context.Context) error {
		order, err := s.repository.GetForUpdate(ctx, orderID)
		if err != nil {
			if errors.Is(err, errs.ErrOrderNotFound) {
				return errs.ErrOrderNotFound
			}

			return fmt.Errorf("%s: %w", op, err)
		}

		switch order.Status {
		case model.OrderStatusPaid, model.OrderStatusAssembled:
			return errs.ErrOrderAlreadyPaid
		case model.OrderStatusCancelled:
			return errs.ErrOrderCancelled
		case model.OrderStatusPendingPayment:
		default:
			return fmt.Errorf("%s: неизвестный статус заказа %q", op, order.Status)
		}
		txUUID, err := s.paymentClient.Pay(ctx, orderID)
		if err != nil {
			return fmt.Errorf("%s: оплата: %w", op, err)
		}

		if err := s.repository.Pay(ctx, orderID, txUUID); err != nil {
			return fmt.Errorf("%s: сохранение: %w", op, err)
		}

		stored, err = s.repository.Get(ctx, orderID)
		if err != nil {
			return fmt.Errorf("%s: чтение после оплаты: %w", op, err)
		}
		orderPaidEvent := model.OrderPaidEvent{
			EventUUID: uuid.New().String(),
			OrderUUID: stored.OrderUUID.String(),
			UserUUID:  stored.UserUUID.String(),
		}
		if err := s.producer.SendOrderPaid(ctx, orderPaidEvent); err != nil {
			return fmt.Errorf("%s: отправление сообщения об оплате заказа в kafka %w", op, err)
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("%s: оплатить заказ %w", op, err)
	}
	return stored, nil
}
