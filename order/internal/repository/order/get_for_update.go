package order

import (
	"context"
	"errors"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/repository/converter"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/repository/record"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repository) GetForUpdate(ctx context.Context, orderID uuid.UUID) (*model.Order, error) {
	querier := r.getter.DefaultTrOrDB(ctx, r.pool)
	const orderQuery = `
		SELECT uuid, user_uuid, status, transaction_uuid, created_at, updated_at
		FROM orders
		WHERE uuid = $1
		FOR UPDATE`
	var rec record.Order
	err := querier.QueryRow(ctx, orderQuery, orderID).Scan(
		&rec.OrderUUID,
		&rec.UserUUID,
		&rec.Status,
		&rec.TransactionUUID,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrOrderNotFound
		}
		return nil, err
	}

	const partsQuery = `SELECT part_type, part_uuid, price FROM order_items WHERE order_uuid = $1`
	rows, err := querier.Query(ctx, partsQuery, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var totalPrice int64
	for rows.Next() {
		var part record.Part
		if err := rows.Scan(&part.PartType, &part.PartUUID, &part.TotalPrice); err != nil {
			return nil, err
		}
		if part.PartType != record.PartTypeHull && part.PartType != record.PartTypeEngine && part.PartType != record.PartTypeShield && part.PartType != record.PartTypeWeapon {
			return nil, fmt.Errorf("неизвестный тип детали заказа: %q", part.PartType)
		}
		totalPrice += part.TotalPrice
		switch part.PartType {
		case record.PartTypeHull:
			rec.Hull = part
		case record.PartTypeEngine:
			rec.Engine = part
		case record.PartTypeShield:
			rec.Shield = &part
		case record.PartTypeWeapon:
			rec.Weapon = &part
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rec.TotalPrice = totalPrice
	order := converter.RecordToModel(&rec)
	return &order, nil
}
