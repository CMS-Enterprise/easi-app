package dataloaders

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/cms-enterprise/easi-app/pkg/apperrors"
	"github.com/cms-enterprise/easi-app/pkg/models"
)

// A linked system that CEDAR no longer returns must only fail its own lookup, not every lookup in the same batch.
func TestGetCedarSystemByIDMissingSystemOnlyFailsItsOwnKey(t *testing.T) {
	t.Parallel()

	foundIDs := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	missingID := uuid.New()

	ctx := CTXWithLoaders(context.Background(), func() *Dataloaders {
		return NewDataloaders(
			nil,
			nil,
			func(context.Context) ([]*models.CedarSystem, error) {
				systems := make([]*models.CedarSystem, 0, len(foundIDs))
				for _, id := range foundIDs {
					systems = append(systems, &models.CedarSystem{ID: id})
				}
				return systems, nil
			},
			nil,
		)
	})

	requestedIDs := []uuid.UUID{foundIDs[0], missingID, foundIDs[1], foundIDs[2]}
	results := make([]*models.CedarSystem, len(requestedIDs))
	errs := make([]error, len(requestedIDs))

	// load concurrently so all keys land in the same dataloader batch
	var wg sync.WaitGroup
	for i, id := range requestedIDs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = GetCedarSystemByID(ctx, id)
		}()
	}
	wg.Wait()

	for i, id := range requestedIDs {
		if id == missingID {
			require.Nil(t, results[i])
			var notFound *apperrors.ResourceNotFoundError
			require.True(t, errors.As(errs[i], &notFound), "expected ResourceNotFoundError, got %v", errs[i])
			continue
		}

		require.NoError(t, errs[i])
		require.NotNil(t, results[i])
		require.Equal(t, id, results[i].ID)
	}
}
