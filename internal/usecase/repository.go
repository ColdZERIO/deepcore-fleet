package usecase

import (
	"context"

	"github.com/ColdZERIO/deepcore-fleet/internal/domain"
)

type DroneRepository interface {
	GetByID(ctx context.Context, id string) (domain.Drone, error)
	List(ctx context.Context) ([]domain.Drone, error)
}
