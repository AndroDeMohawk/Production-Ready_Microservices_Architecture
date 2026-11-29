package model

import (
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
)

type compatibilityChecker struct{}

func NewCompatibilityChecker() *compatibilityChecker {
	return &compatibilityChecker{}
}

func (c *compatibilityChecker) Check(parts []Part) error {
	var hull *HullProperties
	var engine *EngineProperties
	var shield *ShieldProperties
	var weapon *WeaponProperties
	for i := range parts {
		p := &parts[i]
		if !p.properties.ValidFor(p.partType) {
			return fmt.Errorf("деталь %s имеет свойства, не соответствующие типу: %w", p.uuid, errs.ErrInvalidProperties)
		}
		switch p.partType {
		case PartTypeHull:
			if hull != nil {
				return fmt.Errorf("корабль не может содержать более одного корпуса: %w", errs.ErrInvalidProperties)
			}
			hull = p.properties.hull
		case PartTypeEngine:
			if engine != nil {
				return fmt.Errorf("корабль не может содержать более одного двигателя: %w", errs.ErrInvalidProperties)
			}
			engine = p.properties.engine
		case PartTypeShield:
			if shield != nil {
				return fmt.Errorf("корабль не может содержать более одного щита: %w", errs.ErrInvalidProperties)
			}
			shield = p.properties.shield
		case PartTypeWeapon:
			if weapon != nil {
				return fmt.Errorf("корабль не может содержать более одного оружия: %w", errs.ErrInvalidProperties)
			}
			weapon = p.properties.weapon
		default:
			return fmt.Errorf("неизвестный тип детали %q: %w", p.partType, errs.ErrInvalidProperties)
		}
	}
	if hull == nil {
		return fmt.Errorf("для сборки требуется корпус: %w", errs.ErrInvalidProperties)
	}
	if engine != nil && !hull.CanSupport(engine) {
		return fmt.Errorf("корпус не выдерживает выбранный двигатель: %w", errs.ErrInvalidProperties)
	}
	if shield != nil && weapon != nil && shield.ConflictsWith(weapon) {
		return fmt.Errorf("выбранные щит и оружие несовместимы: %w", errs.ErrInvalidProperties)
	}
	return nil
}
