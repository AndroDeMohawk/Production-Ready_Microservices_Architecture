package model

import (
	"encoding/json"
	"fmt"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
)

type PartProperties struct {
	hull   *HullProperties
	engine *EngineProperties
	shield *ShieldProperties
	weapon *WeaponProperties
}

func (p PartProperties) MarshalJSON() ([]byte, error) {
	return json.Marshal(partPropertiesJSON{Hull: hullJSONValue(p.hull), Engine: engineJSONValue(p.engine), Shield: shieldJSONValue(p.shield), Weapon: weaponJSONValue(p.weapon)})
}

func (p *PartProperties) UnmarshalJSON(data []byte) error {
	var value partPropertiesJSON
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PartProperties{}
	if string(data) == "null" {
		return fmt.Errorf("свойства детали не заданы: %w", errs.ErrInvalidProperties)
	}
	count := 0
	if value.Hull != nil {
		count++
		p.hull = &HullProperties{strength: Strength(value.Hull.Strength)}
	}
	if value.Engine != nil {
		count++
		p.engine = &EngineProperties{class: EngineClass(value.Engine.Class), requiredStrength: RequireStrength(value.Engine.RequiredStrength)}
	}
	if value.Shield != nil {
		count++
		p.shield = &ShieldProperties{shieldType: ShieldType(value.Shield.ShieldType)}
	}
	if value.Weapon != nil {
		count++
		p.weapon = &WeaponProperties{weaponType: WeaponType(value.Weapon.WeaponType)}
	}
	if count != 1 {
		return fmt.Errorf("свойства детали должны содержать ровно один вариант: %w", errs.ErrInvalidProperties)
	}
	return nil
}

type partPropertiesJSON struct {
	Hull   *hullJSON   `json:"hull,omitempty"`
	Engine *engineJSON `json:"engine,omitempty"`
	Shield *shieldJSON `json:"shield,omitempty"`
	Weapon *weaponJSON `json:"weapon,omitempty"`
}
type hullJSON struct {
	Strength int `json:"strength"`
}
type engineJSON struct {
	Class            string `json:"class"`
	RequiredStrength int    `json:"required_strength"`
}
type shieldJSON struct {
	ShieldType string `json:"shield_type"`
}
type weaponJSON struct {
	WeaponType string `json:"weapon_type"`
}

func hullJSONValue(v *HullProperties) *hullJSON {
	if v == nil {
		return nil
	}
	return &hullJSON{Strength: int(v.strength)}
}
func engineJSONValue(v *EngineProperties) *engineJSON {
	if v == nil {
		return nil
	}
	return &engineJSON{Class: string(v.class), RequiredStrength: int(v.requiredStrength)}
}
func shieldJSONValue(v *ShieldProperties) *shieldJSON {
	if v == nil {
		return nil
	}
	return &shieldJSON{ShieldType: string(v.shieldType)}
}
func weaponJSONValue(v *WeaponProperties) *weaponJSON {
	if v == nil {
		return nil
	}
	return &weaponJSON{WeaponType: string(v.weaponType)}
}

func (p PartProperties) ValidFor(partType PartType) bool {
	count := 0
	if p.hull != nil {
		count++
	}
	if p.engine != nil {
		count++
	}
	if p.shield != nil {
		count++
	}
	if p.weapon != nil {
		count++
	}
	if count != 1 {
		return false
	}
	switch partType {
	case PartTypeHull:
		return p.hull != nil
	case PartTypeEngine:
		return p.engine != nil
	case PartTypeShield:
		return p.shield != nil
	case PartTypeWeapon:
		return p.weapon != nil
	default:
		return false
	}
}

func (p *PartProperties) Hull() *HullProperties     { return p.hull }
func (p *PartProperties) Engine() *EngineProperties { return p.engine }
func (p *PartProperties) Shield() *ShieldProperties { return p.shield }
func (p *PartProperties) Weapon() *WeaponProperties { return p.weapon }
