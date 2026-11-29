package model

import (
	"fmt"
	"time"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	"github.com/google/uuid"
)

type Part struct {
	uuid          uuid.UUID
	name          string
	description   string
	partType      PartType
	price         int64
	stockQuantity int
	reserved      int
	properties    PartProperties
	createdAt     time.Time
}

func RestorePart(partUUID uuid.UUID, name, description string, partType PartType, price int64,
	stockQuantity, reserved int, properties PartProperties, createdAt time.Time) Part {
	return Part{
		uuid:          partUUID,
		name:          name,
		description:   description,
		partType:      partType,
		price:         price,
		stockQuantity: stockQuantity,
		reserved:      reserved,
		properties:    properties,
		createdAt:     createdAt,
	}
}

func (p *Part) Reserve() error {
	if p.reserved >= p.stockQuantity || p.reserved < 0 {
		return errs.ErrOutOfStock
	}
	p.reserved++
	return nil
}
func (p *Part) Release() error {
	if p.reserved <= 0 {
		return errs.ErrNothingToRelease
	}
	p.reserved--
	return nil
}

func (p *Part) SetReserved(reserved int) { p.reserved = reserved }

func (p *Part) Available() int {
	return p.stockQuantity - p.reserved
}

func (p *Part) ValidateReservation() error {
	if p.reserved < 0 || p.reserved > p.stockQuantity {
		return fmt.Errorf("резерв детали выходит за доступный остаток: %w", errs.ErrOutOfStock)
	}
	return nil
}

// ==============ГЕТТЕРЫ==============

func (p *Part) UUID() uuid.UUID { return p.uuid }

func (p *Part) Name() string {
	return p.name
}

func (p *Part) Description() string {
	return p.description
}

func (p *Part) PartType() PartType {
	return p.partType
}

func (p *Part) Price() int64 {
	return p.price
}

func (p *Part) StockQuantity() int {
	return p.stockQuantity
}

func (p *Part) Reserved() int {
	return p.reserved
}

func (p *Part) Properties() PartProperties {
	return p.properties
}

func (p *Part) CreatedAt() time.Time {
	return p.createdAt
}
