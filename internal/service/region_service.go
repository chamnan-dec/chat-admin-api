package service

import (
	"context"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/chamnan-dec/chat-admin-api/internal/repository"
)

type RegionService struct {
	repo repository.RegionRepository
}

func NewRegionService(r repository.RegionRepository) *RegionService {
	return &RegionService{repo: r}
}

func (s *RegionService) List(ctx context.Context) ([]models.Region, error) {
	return s.repo.List(ctx)
}

func (s *RegionService) Get(ctx context.Context, id string) (*models.Region, error) {
	return s.repo.Get(ctx, id)
}

func (s *RegionService) Create(ctx context.Context, r *models.Region) error {
	return s.repo.Create(ctx, r)
}

func (s *RegionService) Update(ctx context.Context, r *models.Region) error {
	return s.repo.Update(ctx, r)
}

func (s *RegionService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
