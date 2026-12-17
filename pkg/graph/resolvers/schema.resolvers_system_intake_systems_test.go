package resolvers

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/cms-enterprise/easi-app/pkg/appcontext"
	"github.com/cms-enterprise/easi-app/pkg/models"
	"github.com/cms-enterprise/easi-app/pkg/sqlutils"
	"github.com/cms-enterprise/easi-app/pkg/storage"
	"github.com/cms-enterprise/easi-app/pkg/testconfig/useraccountstoretestconfigs"
	"github.com/cms-enterprise/easi-app/pkg/testhelpers"
)

// A system intake linked to a system that CEDAR no longer returns must still load. A GraphQL error on
// `cedarSystem` makes the client discard the whole systemIntake response (Apollo's default errorPolicy),
// which renders the request page as Not Found.
func (s *GraphQLTestSuite) TestSystemIntakeWithLinkedSystemMissingFromCedarStillLoads() {
	princ, err := useraccountstoretestconfigs.GetTestPrincipal(s.store, "TEST", true)
	s.Require().NoError(err)
	ctx := appcontext.WithPrincipal(context.Background(), princ)

	intake, err := storage.CreateSystemIntake(ctx, s.store, &models.SystemIntake{
		EUAUserID:   testhelpers.RandomEUAIDNull(),
		RequestType: models.SystemIntakeRequestTypeNEW,
	})
	s.Require().NoError(err)

	// this test suite's CEDAR system lookup returns no systems, so any linked system is missing from CEDAR
	missingSystemID := uuid.New()
	err = sqlutils.WithTransaction(ctx, s.store, func(tx *sqlx.Tx) error {
		return s.store.SetSystemIntakeSystems(ctx, tx, intake.ID, []*models.SystemRelationshipInput{
			{
				CedarSystemID:          &missingSystemID,
				SystemRelationshipType: []models.SystemRelationshipType{models.SystemRelationshipTypePrimarySupport},
			},
		})
	})
	s.Require().NoError(err)

	var resp struct {
		SystemIntake struct {
			ID      string
			Systems []struct {
				ID string
			}
			SystemIntakeSystems []struct {
				SystemID    string
				CedarSystem *struct {
					ID string
				}
			}
		}
	}

	err = s.client.Post(fmt.Sprintf(
		`query {
			systemIntake(id: "%s") {
				id
				systems {
					id
				}
				systemIntakeSystems {
					systemID
					cedarSystem {
						id
					}
				}
			}
		}`, intake.ID), &resp, s.addAuthWithAllJobCodesToGraphQLClientTest(testhelpers.RandomEUAID()))
	s.Require().NoError(err)

	s.Equal(intake.ID.String(), resp.SystemIntake.ID)
	s.Empty(resp.SystemIntake.Systems)
	s.Require().Len(resp.SystemIntake.SystemIntakeSystems, 1)
	s.Equal(missingSystemID.String(), resp.SystemIntake.SystemIntakeSystems[0].SystemID)
	s.Nil(resp.SystemIntake.SystemIntakeSystems[0].CedarSystem)
}
