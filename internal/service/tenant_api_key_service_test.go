package service

import (
	"context"
	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"testing"
	"time"

	"github.com/chamnan-dec/chat-admin-api/internal/repository/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTenantAPIKeyService_ListByTenant(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockTenantAPIKeyRepository(t)

	tenantID := "tenant-1"
	now := time.Now()

	expected := []models.TenantAPIKey{
		{ID: "k1", TenantID: tenantID, APIToken: "token-1", Enable: true, CreatedAt: now},
	}

	mockRepo.On("ListByTenant", mock.Anything, tenantID).Return(expected, nil)

	svc := NewTenantAPIKeyService(mockRepo)

	got, err := svc.ListByTenant(ctx, tenantID)
	require.NoError(t, err)
	require.Equal(t, expected, got)
}
