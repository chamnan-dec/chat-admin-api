package service

import (
	"context"
	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/chamnan-dec/chat-admin-api/internal/repository/mocks"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTenantService_List(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockTenantRepository(t)

	expected := []models.Tenant{
		{ID: "t1", RegionID: "r1", AppName: "app-a", SchemaName: "tenant_a"},
	}

	mockRepo.On("List", mock.Anything).Return(expected, nil)

	svc := NewTenantService(mockRepo)

	got, err := svc.List(ctx)
	require.NoError(t, err)
	require.Equal(t, expected, got)
}
