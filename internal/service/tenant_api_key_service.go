package service

import (
	"context"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/chamnan-dec/chat-admin-api/internal/repository"
)

type TenantAPIKeyService struct {
	repo repository.TenantAPIKeyRepository
}

func NewTenantAPIKeyService(r repository.TenantAPIKeyRepository) *TenantAPIKeyService {
	return &TenantAPIKeyService{repo: r}
}

func (s *TenantAPIKeyService) ListByTenant(ctx context.Context, tenantID string) ([]models.TenantAPIKey, error) {
	return s.repo.ListByTenant(ctx, tenantID)
}

func (s *TenantAPIKeyService) Create(ctx context.Context, key *models.TenantAPIKey) error {
	return s.repo.Create(ctx, key)
}

func (s *TenantAPIKeyService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
