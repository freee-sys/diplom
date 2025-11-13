package repository

import (
    "context"

    "github.com/google/uuid"

    "bnet/core/internal/domain"
)

type VirtualNeRepository interface {
    Create(ctx context.Context, ne *domain.VirtualNetworkElement) error
    Update(ctx context.Context, ne *domain.VirtualNetworkElement) error
    Delete(ctx context.Context, id uuid.UUID) error
    Get(ctx context.Context, id uuid.UUID) (*domain.VirtualNetworkElement, error)
}
