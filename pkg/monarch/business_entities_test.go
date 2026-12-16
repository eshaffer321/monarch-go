package monarch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eshaffer321/monarch-go/v2/internal/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupBusinessEntityTestClient(mockTransport *MockTransport) *Client {
	client := &Client{
		transport:   mockTransport,
		queryLoader: graphql.NewQueryLoader(),
		options:     &ClientOptions{},
		baseURL:     "https://api.test.com",
	}
	client.initServices()
	return client
}

func TestBusinessEntityService_List(t *testing.T) {
	mockTransport := new(MockTransport)
	client := setupBusinessEntityTestClient(mockTransport)

	response := `{
		"businessEntities": [
			{
				"id": "12354",
				"name": "sum buziness",
				"logoUrl": null,
				"color": "#000000",
				"__typename": "BusinessEntity"
			},
			{
				"id": "654789",
				"name": "other business",
				"logoUrl": "https://cdn.monarch.com/logos/biz.png",
				"color": null,
				"__typename": "BusinessEntity"
			},
			{
				"id": "123798654",
				"name": "trust",
				"logoUrl": null,
				"color": "#dddddd",
				"__typename": "BusinessEntity"
			}
		]
	}`

	mockTransport.On(
		"Execute",
		mock.Anything,
		mock.MatchedBy(func(q string) bool {
			return strings.Contains(q, "Common_GetBusinessEntitiesSummary") &&
				strings.Contains(q, "businessEntities")
		}),
		mock.Anything,
		mock.Anything,
	).Return(response, nil)

	entities, err := client.BusinessEntities.List(context.Background())
	require.NoError(t, err)
	require.Len(t, entities, 3)

	assert.Equal(t, "12354", entities[0].ID)
	assert.Equal(t, "sum buziness", entities[0].Name)
	assert.Equal(t, "", entities[0].LogoURL)
	assert.Equal(t, "#000000", entities[0].Color)

	assert.Equal(t, "654789", entities[1].ID)
	assert.Equal(t, "other business", entities[1].Name)
	assert.Equal(t, "https://cdn.monarch.com/logos/biz.png", entities[1].LogoURL)
	assert.Equal(t, "", entities[1].Color)

	assert.Equal(t, "123798654", entities[2].ID)
	assert.Equal(t, "trust", entities[2].Name)
	assert.Equal(t, "#dddddd", entities[2].Color)

	mockTransport.AssertExpectations(t)
}

func TestBusinessEntityService_List_Empty(t *testing.T) {
	tests := []struct {
		name     string
		response string
	}{
		{name: "empty array", response: `{"businessEntities": []}`},
		{name: "null list", response: `{"businessEntities": null}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockTransport := new(MockTransport)
			client := setupBusinessEntityTestClient(mockTransport)

			mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
				Return(tc.response, nil)

			entities, err := client.BusinessEntities.List(context.Background())
			require.NoError(t, err)
			assert.NotNil(t, entities)
			assert.Empty(t, entities)
			mockTransport.AssertExpectations(t)
		})
	}
}

func TestBusinessEntityService_List_TransportError(t *testing.T) {
	mockTransport := new(MockTransport)
	client := setupBusinessEntityTestClient(mockTransport)

	transportErr := errors.New("network down")
	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return(nil, transportErr)

	entities, err := client.BusinessEntities.List(context.Background())
	require.Error(t, err)
	assert.Nil(t, entities)
	assert.ErrorIs(t, err, transportErr)
	assert.Contains(t, err.Error(), "failed to get business entities")
	mockTransport.AssertExpectations(t)
}

func TestBusinessEntityService_Get(t *testing.T) {
	mockTransport := new(MockTransport)
	client := setupBusinessEntityTestClient(mockTransport)

	response := `{
		"businessEntity": {
			"id": "12354",
			"name": "Acme LLC",
			"logoUrl": "https://cdn.monarch.com/logos/acme.png",
			"color": "#112233",
			"description": "Consulting business",
			"notes": "Quarterly estimated taxes",
			"structure": "llc",
			"accountsCount": 3,
			"transactionsCount": 142,
			"createdAt": "2026-01-15T12:34:56.123456+00:00",
			"updatedAt": "2026-06-20T08:15:00Z"
		}
	}`

	mockTransport.On(
		"Execute",
		mock.Anything,
		mock.MatchedBy(func(q string) bool {
			return strings.Contains(q, "GetBusinessEntity") &&
				strings.Contains(q, "businessEntity(id: $id)")
		}),
		mock.MatchedBy(func(vars map[string]interface{}) bool {
			return vars["id"] == "12354"
		}),
		mock.Anything,
	).Return(response, nil)

	entity, err := client.BusinessEntities.Get(context.Background(), "  12354  ")
	require.NoError(t, err)
	require.NotNil(t, entity)

	assert.Equal(t, "12354", entity.ID)
	assert.Equal(t, "Acme LLC", entity.Name)
	assert.Equal(t, "https://cdn.monarch.com/logos/acme.png", entity.LogoURL)
	assert.Equal(t, "#112233", entity.Color)
	assert.Equal(t, "Consulting business", entity.Description)
	assert.Equal(t, "Quarterly estimated taxes", entity.Notes)
	assert.Equal(t, "llc", entity.Structure)
	assert.Equal(t, 3, entity.AccountsCount)
	assert.Equal(t, 142, entity.TransactionsCount)
	require.NotNil(t, entity.CreatedAt)
	assert.Equal(t, time.Date(2026, 1, 15, 12, 34, 56, 123456000, time.UTC), entity.CreatedAt.UTC())
	require.NotNil(t, entity.UpdatedAt)
	assert.Equal(t, time.Date(2026, 6, 20, 8, 15, 0, 0, time.UTC), entity.UpdatedAt.UTC())

	mockTransport.AssertExpectations(t)
}

func TestBusinessEntityService_Get_AllNullableFieldsNull(t *testing.T) {
	mockTransport := new(MockTransport)
	client := setupBusinessEntityTestClient(mockTransport)

	response := `{
		"businessEntity": {
			"id": "999",
			"name": "Minimal Entity",
			"logoUrl": null,
			"color": null,
			"description": null,
			"notes": null,
			"structure": "other",
			"accountsCount": 0,
			"transactionsCount": 0,
			"createdAt": null,
			"updatedAt": null
		}
	}`

	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return(response, nil)

	entity, err := client.BusinessEntities.Get(context.Background(), "999")
	require.NoError(t, err)
	require.NotNil(t, entity)
	assert.Equal(t, "999", entity.ID)
	assert.Equal(t, "Minimal Entity", entity.Name)
	assert.Equal(t, "", entity.LogoURL)
	assert.Equal(t, "", entity.Color)
	assert.Equal(t, "", entity.Description)
	assert.Equal(t, "", entity.Notes)
	assert.Equal(t, "other", entity.Structure)
	assert.Equal(t, 0, entity.AccountsCount)
	assert.Equal(t, 0, entity.TransactionsCount)
	assert.Nil(t, entity.CreatedAt)
	assert.Nil(t, entity.UpdatedAt)

	// Verify zero counts are preserved on JSON serialization (no omitempty on counts)
	marshaled, err := json.Marshal(entity)
	require.NoError(t, err)
	assert.Contains(t, string(marshaled), `"accountsCount":0`)
	assert.Contains(t, string(marshaled), `"transactionsCount":0`)

	mockTransport.AssertExpectations(t)
}

func TestBusinessEntityService_Get_EmptyID(t *testing.T) {
	for _, id := range []string{"", "   ", "\t\n"} {
		t.Run("id="+id, func(t *testing.T) {
			mockTransport := new(MockTransport)
			client := setupBusinessEntityTestClient(mockTransport)

			entity, err := client.BusinessEntities.Get(context.Background(), id)
			require.Error(t, err)
			assert.Nil(t, entity)
			assert.ErrorIs(t, err, ErrInvalidRequest)
			mockTransport.AssertNotCalled(t, "Execute", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestBusinessEntityService_Get_NotFound(t *testing.T) {
	mockTransport := new(MockTransport)
	client := setupBusinessEntityTestClient(mockTransport)

	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return(`{"businessEntity": null}`, nil)

	entity, err := client.BusinessEntities.Get(context.Background(), "missing-id")
	require.Error(t, err)
	assert.Nil(t, entity)
	assert.ErrorIs(t, err, ErrNotFound)
	mockTransport.AssertExpectations(t)
}

func TestBusinessEntityService_Get_TransportError(t *testing.T) {
	mockTransport := new(MockTransport)
	client := setupBusinessEntityTestClient(mockTransport)

	transportErr := errors.New("connection reset")
	mockTransport.On("Execute", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).
		Return(nil, transportErr)

	entity, err := client.BusinessEntities.Get(context.Background(), "12354")
	require.Error(t, err)
	assert.Nil(t, entity)
	assert.ErrorIs(t, err, transportErr)
	assert.Contains(t, err.Error(), "failed to get business entity")
	mockTransport.AssertExpectations(t)
}

func TestBusinessEntityService_TransportEndToEnd(t *testing.T) {
	type gqlPayload struct {
		Query         string                 `json:"query"`
		OperationName string                 `json:"operationName"`
		Variables     map[string]interface{} `json:"variables"`
	}

	var received []gqlPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p gqlPayload
		require.NoError(t, json.NewDecoder(r.Body).Decode(&p))
		received = append(received, p)

		w.Header().Set("Content-Type", "application/json")
		switch p.OperationName {
		case "Common_GetBusinessEntitiesSummary":
			_, _ = w.Write([]byte(`{"data":{"businessEntities":[{"id":"12354","name":"sum buziness","logoUrl":null,"color":"#000000"}]}}`))
		case "GetBusinessEntity":
			_, _ = w.Write([]byte(`{"data":{"businessEntity":{"id":"12354","name":"sum buziness","logoUrl":null,"color":"#000000","structure":"llc","accountsCount":2,"transactionsCount":10}}}`))
		default:
			t.Errorf("unexpected operationName: %q", p.OperationName)
			http.Error(w, "unexpected operation", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client, err := NewClient(&ClientOptions{
		BaseURL: server.URL,
		Token:   "test-token",
	})
	require.NoError(t, err)
	require.NotNil(t, client.BusinessEntities)

	entities, err := client.BusinessEntities.List(context.Background())
	require.NoError(t, err)
	require.Len(t, entities, 1)
	assert.Equal(t, "12354", entities[0].ID)

	entity, err := client.BusinessEntities.Get(context.Background(), "12354")
	require.NoError(t, err)
	require.NotNil(t, entity)
	assert.Equal(t, "llc", entity.Structure)
	assert.Equal(t, 2, entity.AccountsCount)

	require.Len(t, received, 2)
	assert.Equal(t, "Common_GetBusinessEntitiesSummary", received[0].OperationName)
	assert.Contains(t, received[0].Query, "businessEntities")
	assert.Equal(t, "GetBusinessEntity", received[1].OperationName)
	assert.Equal(t, "12354", received[1].Variables["id"])
}
