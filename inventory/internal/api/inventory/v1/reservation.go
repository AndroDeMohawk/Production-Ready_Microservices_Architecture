package v1

import (
	"context"

	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	inventoryv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/inventory/v1"
	"github.com/go-faster/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *api) ValidateCompatibility(ctx context.Context, req *inventoryv1.ValidateCompatibilityRequest) (*inventoryv1.ValidateCompatibilityResponse, error) {
	if req.GetHullUuid() == "" || req.GetEngineUuid() == "" {
		return nil, status.Error(codes.InvalidArgument, "корпус и двигатель обязательны")
	}
	ids := []string{req.GetHullUuid(), req.GetEngineUuid()}
	if req.GetShieldUuid() != "" {
		ids = append(ids, req.GetShieldUuid())
	}
	if req.GetWeaponUuid() != "" {
		ids = append(ids, req.GetWeaponUuid())
	}
	if err := a.service.ValidateCompatibility(ctx, ids); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &inventoryv1.ValidateCompatibilityResponse{}, nil
}

func (a *api) ReserveParts(ctx context.Context, req *inventoryv1.ReservePartsRequest) (*inventoryv1.ReservePartsResponse, error) {
	if err := a.service.ReserveParts(ctx, req.GetUuids()); err != nil {
		return nil, reservationError(err)
	}
	return &inventoryv1.ReservePartsResponse{}, nil
}

func (a *api) ReleaseParts(ctx context.Context, req *inventoryv1.ReleasePartsRequest) (*inventoryv1.ReleasePartsResponse, error) {
	if err := a.service.ReleaseParts(ctx, req.GetUuids()); err != nil {
		return nil, reservationError(err)
	}
	return &inventoryv1.ReleasePartsResponse{}, nil
}

func reservationError(err error) error {
	if errors.Is(err, errs.ErrParsingUUID) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.Is(err, errs.ErrPartsNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.FailedPrecondition, err.Error())
}
