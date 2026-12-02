package v1

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/api/converter"
	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/inventory/internal/errors"
	inventoryv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/inventory/v1"
	"github.com/go-faster/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *api) CommitParts(ctx context.Context, r *inventoryv1.CommitPartsRequest) (*inventoryv1.CommitPartsResponse, error) {
	input := converter.CommitPartsRequestToInput(r)
	if err := a.service.CommitParts(ctx, input.IDs); err != nil {
		if errors.Is(err, errs.ErrParsingUUID) {
			return nil, status.Errorf(codes.InvalidArgument, "ошибка парсинга uuid: %s", err)
		}
		if errors.Is(err, errs.ErrPartsNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		if errors.Is(err, errs.ErrOutOfStock) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &inventoryv1.CommitPartsResponse{}, nil
}
