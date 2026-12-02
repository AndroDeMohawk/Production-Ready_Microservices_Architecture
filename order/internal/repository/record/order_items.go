package record

import "github.com/google/uuid"

type PartType string

const (
	PartTypeHull   = "hull"
	PartTypeEngine = "engine"
	PartTypeShield = "shield"
	PartTypeWeapon = "weapon"
)

type Part struct {
	PartUUID   uuid.UUID
	PartType   PartType
	TotalPrice int64
}
