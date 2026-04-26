package service

import (
	"context"
	"feature-flag-service/internal/cache"
	"feature-flag-service/internal/model"
	"feature-flag-service/internal/repository"
)

type FlagServiceInterface interface {
	GetFlags(ctx context.Context, appName string, environment string) ([]model.FeatureFlag, bool, error)
	CreateFlag(ctx context.Context, flag model.FeatureFlag) error
	ToggleFlag(ctx context.Context, appName string, environment string, key string, enabled bool) error
	DeleteFlag(ctx context.Context, appName string, environment string, key string) error
}

type FlagService struct {
	repo  repository.FlagRepositoryInterface
	cache *cache.FlagCache
}

func NewFlagService(repo repository.FlagRepositoryInterface, cache *cache.FlagCache) *FlagService {
	return &FlagService{
		repo:  repo,
		cache: cache,
	}
}

func cacheKey(appName string, environment string) string {
	return appName + ":" + environment
}

func (s *FlagService) GetFlags(ctx context.Context, appName string, environment string) ([]model.FeatureFlag, bool, error) {
	key := cacheKey(appName, environment)
	if flags, ok := s.cache.GetFresh(key); ok {
		return flags, false, nil
	}

	flags, err := s.repo.GetAll(ctx, appName, environment)
	if err == nil {
		s.cache.Set(key, flags)
		return flags, false, nil
	}

	if staleFlags, ok := s.cache.GetStale(key); ok {
		return staleFlags, true, nil
	}

	return nil, false, err
}

func (s *FlagService) CreateFlag(ctx context.Context, flag model.FeatureFlag) error {
	if err := s.repo.Create(ctx, flag); err != nil {
		return err
	}
	s.cache.Invalidate(cacheKey(flag.AppName, string(flag.Environment)))
	return nil
}

func (s *FlagService) ToggleFlag(ctx context.Context, appName string, environment string, key string, enabled bool) error {
	if err := s.repo.UpdateEnabled(ctx, appName, environment, key, enabled); err != nil {
		return err
	}
	s.cache.Invalidate(cacheKey(appName, environment))
	return nil
}

func (s *FlagService) DeleteFlag(ctx context.Context, appName string, environment string, key string) error {
	if err := s.repo.Delete(ctx, appName, environment, key); err != nil {
		return err
	}
	s.cache.Invalidate(cacheKey(appName, environment))
	return nil
}
