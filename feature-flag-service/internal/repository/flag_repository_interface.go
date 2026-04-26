package repository

import (
	"context"
	"feature-flag-service/internal/model"
)

// FlagRepositoryInterface defines the methods for interacting with feature flags.
type FlagRepositoryInterface interface {
	Create(ctx context.Context, flag model.FeatureFlag) error
	UpdateEnabled(ctx context.Context, appName string, environment string, key string, enabled bool) error
	Delete(ctx context.Context, appName string, environment string, key string) error
	GetAll(ctx context.Context, appName string, environment string) ([]model.FeatureFlag, error)
}
