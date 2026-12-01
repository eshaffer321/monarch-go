package monarch

import (
	"context"

	"github.com/pkg/errors"
)

// householdService implements the HouseholdService interface.
type householdService struct {
	client *Client
}

// Get retrieves the current user's household and its members.
func (s *householdService) Get(ctx context.Context) (*Household, error) {
	query := s.client.loadQuery("household/get.graphql")

	var result struct {
		MyHousehold *Household `json:"myHousehold"`
	}

	if err := s.client.executeGraphQL(ctx, query, nil, &result); err != nil {
		return nil, errors.Wrap(err, "failed to get household")
	}

	if result.MyHousehold == nil {
		return nil, errors.New("no household found")
	}

	return result.MyHousehold, nil
}
