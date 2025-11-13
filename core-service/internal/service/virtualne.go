package service

import (
    "context"

    "github.com/google/uuid"

    "bnet/core/internal/domain"
    "bnet/core/internal/repository"
)

type VirtualNeService struct {
    repo repository.VirtualNeRepository
}

func NewVirtualNeService(repo repository.VirtualNeRepository) *VirtualNeService {
    return &VirtualNeService{repo: repo}
}

func (s *VirtualNeService) Create(ctx context.Context, ne domain.VirtualNetworkElement) (*domain.VirtualNetworkElement, error) {
    entity, err := domain.NewVirtualNetworkElement(ne)
    if err != nil {
        return nil, err
    }
    if err := s.repo.Create(ctx, entity); err != nil {
        return nil, err
    }
    return entity, nil
}

func (s *VirtualNeService) Update(ctx context.Context, id uuid.UUID, ne domain.VirtualNetworkElement) (*domain.VirtualNetworkElement, error) {
    ne.ID = id
    if err := ne.Validate(); err != nil {
        return nil, err
    }
    ne.Touch()
    if err := s.repo.Update(ctx, &ne); err != nil {
        return nil, err
    }
    return &ne, nil
}

func (s *VirtualNeService) Delete(ctx context.Context, id uuid.UUID) error {
    return s.repo.Delete(ctx, id)
}

func (s *VirtualNeService) Get(ctx context.Context, id uuid.UUID) (*domain.VirtualNetworkElement, error) {
    return s.repo.Get(ctx, id)
}
