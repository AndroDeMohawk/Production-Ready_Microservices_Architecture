package v1

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/client/grpc/inventory/v1/converter"
	errs "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/errors"
	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/order/internal/model"
	inventoryv1 "github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/shared/pkg/proto/inventory/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type clientAdapter struct {
	grpcClient inventoryv1.InventoryServiceClient
}

func NewClientAdapter(grpcClient inventoryv1.InventoryServiceClient) *clientAdapter {
	return &clientAdapter{
		grpcClient: grpcClient,
	}
}

func (a *clientAdapter) GetPart(ctx context.Context, partID string) (*model.Part, error) {
	const op = "order.client.inventory.getpart"
	resp, err := a.grpcClient.GetPart(ctx, &inventoryv1.GetPartRequest{
		Uuid: partID,
	})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			if st.Code() == codes.NotFound {
				return &model.Part{}, errs.ErrPartNotFound
			}
		}
		return &model.Part{}, fmt.Errorf("%s: %w", op, err)

	}
	return converter.ProtoPartToModel(resp.GetPart()), nil

}
func (a *clientAdapter) ListParts(ctx context.Context, partType model.PartType, uuids []string) ([]*model.Part, error) {
	const op = "order.client.inventory.listparts"
	slog.Info("adapter.inventory нач")
	resp, err := a.grpcClient.ListParts(ctx, &inventoryv1.ListPartsRequest{
		PartType: inventoryv1.PartType(partType),
		Uuids:    uuids,
	})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			if st.Code() == codes.NotFound {
				return []*model.Part{}, errs.ErrPartNotFound
			}
		}
		return []*model.Part{}, fmt.Errorf("%s: %w", op, err)
	}
	protoParts := resp.GetParts()
	parts := make([]*model.Part, 0, len(resp.GetParts()))
	for _, part := range protoParts {

		modelPart := &model.Part{
			UUID:          part.GetUuid(),
			Name:          part.GetName(),
			Description:   part.GetDescription(),
			Price:         part.GetPrice(),
			PartType:      model.PartType(part.GetPartType()),
			StockQuantity: part.GetStockQuantity(),
			CreatedAt:     part.GetCreatedAt().AsTime(),
		}
		parts = append(parts, modelPart)
	}
	slog.Info("adapter.inventory кон ")
	return parts, nil
}

func (a *clientAdapter) ValidateCompatibility(ctx context.Context, hull, engine string, shield, weapon *string) error {
	var shieldID, weaponID string
	if shield != nil {
		shieldID = *shield
	}
	if weapon != nil {
		weaponID = *weapon
	}
	_, err := a.grpcClient.ValidateCompatibility(ctx, &inventoryv1.ValidateCompatibilityRequest{HullUuid: hull, EngineUuid: engine, ShieldUuid: shieldID, WeaponUuid: weaponID})
	return err
}

func (a *clientAdapter) ReserveParts(ctx context.Context, uuids []string) error {
	_, err := a.grpcClient.ReserveParts(ctx, &inventoryv1.ReservePartsRequest{Uuids: uuids})
	return err
}

func (a *clientAdapter) ReleaseParts(ctx context.Context, uuids []string) error {
	_, err := a.grpcClient.ReleaseParts(ctx, &inventoryv1.ReleasePartsRequest{Uuids: uuids})
	return err
}

func (a *clientAdapter) CommitParts(ctx context.Context, IDs []string) error {
	_, err := a.grpcClient.CommitParts(ctx, &inventoryv1.CommitPartsRequest{
		Uuids: IDs,
	})
	return err
}
