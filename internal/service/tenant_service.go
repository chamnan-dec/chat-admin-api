package service

import (
	"context"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/chamnan-dec/chat-admin-api/internal/repository"
)

type TenantService struct {
	repo repository.TenantRepository
}

func NewTenantService(r repository.TenantRepository) *TenantService {
	return &TenantService{repo: r}
}

func (s *TenantService) List(ctx context.Context) ([]models.Tenant, error) {
	return s.repo.List(ctx)
}

func (s *TenantService) Get(ctx context.Context, id string) (*models.Tenant, error) {
	return s.repo.Get(ctx, id)
}

func (s *TenantService) Create(ctx context.Context, t *models.Tenant) error {
	return s.repo.Create(ctx, t)
}

func (s *TenantService) Update(ctx context.Context, t *models.Tenant) error {
	return s.repo.Update(ctx, t)
}

func (s *TenantService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
