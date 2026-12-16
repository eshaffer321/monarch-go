package monarch

import (
	"context"
	"strings"

	"github.com/pkg/errors"
)

// businessEntityService implements the BusinessEntityService interface.
type businessEntityService struct {
	client *Client
}

// List retrieves summary information for all business entities in the current household.
func (s *businessEntityService) List(ctx context.Context) ([]*BusinessEntity, error) {
	query := s.client.loadQuery("business_entities/list.graphql")

	var result struct {
		BusinessEntities []*BusinessEntity `json:"businessEntities"`
	}

	if err := s.client.executeGraphQL(ctx, query, nil, &result); err != nil {
		return nil, errors.Wrap(err, "failed to get business entities")
	}

	if result.BusinessEntities == nil {
		return []*BusinessEntity{}, nil
	}

	return result.BusinessEntities, nil
}

// Get retrieves full details for a single business entity by ID.
func (s *businessEntityService) Get(ctx context.Context, id string) (*BusinessEntity, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrInvalidRequest
	}

	query := s.client.loadQuery("business_entities/get.graphql")

	variables := map[string]interface{}{
		"id": id,
	}

	var result struct {
		BusinessEntity *BusinessEntity `json:"businessEntity"`
	}

	if err := s.client.executeGraphQL(ctx, query, variables, &result); err != nil {
		return nil, errors.Wrap(err, "failed to get business entity")
	}

	if result.BusinessEntity == nil {
		return nil, ErrNotFound
	}

	return result.BusinessEntity, nil
}
