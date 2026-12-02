package input

import "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/model"

import "github.com/google/uuid"

type ListPartsInput struct {
	IDs      []string
	PartType model.PartType
}

type PartFilter struct {
	UUIDs    []uuid.UUID
	PartType model.PartType
}

type PartReservationInput struct{ UUIDs []uuid.UUID }

type CommitPartsInput struct{ IDs []string }
