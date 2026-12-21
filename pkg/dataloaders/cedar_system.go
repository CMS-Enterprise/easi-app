package dataloaders

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/cms-enterprise/easi-app/pkg/appcontext"
	"github.com/cms-enterprise/easi-app/pkg/apperrors"
	"github.com/cms-enterprise/easi-app/pkg/models"
)

func (d *dataReader) getCedarSystemsByIDs(ctx context.Context, cedarSystemIDs []uuid.UUID) ([]*models.CedarSystem, []error) {
	data, err := d.getCedarSystems(ctx)
	if err != nil {
		return nil, []error{err}
	}

	store := map[uuid.UUID]*models.CedarSystem{}

	for _, sys := range data {
		if sys != nil {
			store[sys.ID] = sys
		}
	}

	// dataloadgen requires exactly one result per key, in key order. A linked system that CEDAR no longer returns
	// (e.g. it was removed) gets its own not-found error instead of being skipped, which would fail the whole batch.
	out := make([]*models.CedarSystem, len(cedarSystemIDs))
	errs := make([]error, len(cedarSystemIDs))
	for i, id := range cedarSystemIDs {
		if val, ok := store[id]; ok {
			out[i] = val
			continue
		}

		appcontext.ZLogger(ctx).Warn("linked cedar system not found in CEDAR system summary", zap.String("cedarSystemID", id.String()))
		errs[i] = &apperrors.ResourceNotFoundError{
			Err:      fmt.Errorf("cedar system %s not found", id),
			Resource: models.CedarSystem{},
		}
	}

	return out, errs
}

func GetCedarSystemByID(ctx context.Context, cedarSystemID uuid.UUID) (*models.CedarSystem, error) {
	loaders, ok := loadersFromCTX(ctx)
	if !ok {
		return nil, errors.New("unexpected nil dataloaders in GetCedarSystemByID")
	}

	return loaders.GetCedarSystem.Load(ctx, cedarSystemID)
}
