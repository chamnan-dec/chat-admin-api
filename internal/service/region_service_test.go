package service

import (
	"context"
	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/chamnan-dec/chat-admin-api/internal/repository/mocks"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegionService_List(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockRegionRepository(t)

	expected := []models.Region{
		{ID: "1", Name: "ap-southeast-1", DBName: "db1"},
	}

	mockRepo.On("List", mock.Anything).Return(expected, nil)

	svc := NewRegionService(mockRepo)

	got, err := svc.List(ctx)
	require.NoError(t, err)
	require.Equal(t, expected, got)
}

func TestRegionService_Create(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockRegionRepository(t)

	mockRepo.
		On("Create", mock.Anything, mock.IsType(&models.Region{})).
		Run(func(args mock.Arguments) {
			r := args.Get(1).(*models.Region)
			r.ID = "generated-id"
		}).
		Return(nil)

	svc := NewRegionService(mockRepo)

	reg := &models.Region{Name: "ap-southeast-1", DBName: "db1"}
	err := svc.Create(ctx, reg)
	require.NoError(t, err)
	require.Equal(t, "generated-id", reg.ID)
}
