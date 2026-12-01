package monarch

import (
	"context"
	"errors"
	"testing"

	"github.com/eshaffer321/monarch-go/v2/internal/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHouseholdService_Get(t *testing.T) {
	mockTransport := new(MockTransport)
	client := &Client{
		transport:   mockTransport,
		queryLoader: graphql.NewQueryLoader(),
		options:     &ClientOptions{},
		baseURL:     "https://api.test.com",
	}
	client.initServices()

	response := `{
		"myHousehold": {
			"id": "hh-1",
			"name": "Test Household",
			"users": [
				{
					"id": "user-1",
					"name": "Jane Doe",
					"displayName": "Jane",
					"email": "jane@example.com"
				},
				{
					"id": "user-2",
					"name": "john@example.com",
					"displayName": "john@example.com",
					"email": "john@example.com"
				}
			]
		}
	}`

	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return(response, nil)

	hh, err := client.Household.Get(context.Background())
	require.NoError(t, err)
	require.NotNil(t, hh)
	assert.Equal(t, "hh-1", hh.ID)
	assert.Equal(t, "Test Household", hh.Name)
	require.Len(t, hh.Users, 2)
	assert.Equal(t, "user-1", hh.Users[0].ID)
	assert.Equal(t, "Jane", hh.Users[0].DisplayName)
	assert.Equal(t, "jane@example.com", hh.Users[0].Email)
	mockTransport.AssertExpectations(t)
}

func TestHouseholdService_Get_NilHousehold(t *testing.T) {
	mockTransport := new(MockTransport)
	client := &Client{
		transport:   mockTransport,
		queryLoader: graphql.NewQueryLoader(),
		options:     &ClientOptions{},
		baseURL:     "https://api.test.com",
	}
	client.initServices()

	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return(`{"myHousehold": null}`, nil)

	hh, err := client.Household.Get(context.Background())
	assert.Error(t, err)
	assert.Nil(t, hh)
	assert.Contains(t, err.Error(), "no household found")
	mockTransport.AssertExpectations(t)
}

func TestHouseholdService_Get_TransportError(t *testing.T) {
	mockTransport := new(MockTransport)
	client := &Client{
		transport:   mockTransport,
		queryLoader: graphql.NewQueryLoader(),
		options:     &ClientOptions{},
		baseURL:     "https://api.test.com",
	}
	client.initServices()

	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return("", errors.New("network down"))

	hh, err := client.Household.Get(context.Background())
	assert.Error(t, err)
	assert.Nil(t, hh)
	assert.Contains(t, err.Error(), "failed to get household")
	mockTransport.AssertExpectations(t)
}
