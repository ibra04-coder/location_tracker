package service

import (
	"context"
	"location_tracker/internal/cache"
	"location_tracker/internal/model"
	store "location_tracker/internal/storage"
)

type LocationService interface {
	SaveLocation(ctx context.Context, loc *model.Location) error
	GetLastLocation(ctx context.Context, deviceID string) (*model.Location, error)
	GetLastLocationsBulk(ctx context.Context, deviceIDs []string) ([]*model.Location, error)
}

type locationServiceImpl struct {
	store *store.RedisStore
	cache cache.LocationCache
}

func NewLocationService(s *store.RedisStore, c cache.LocationCache) LocationService {
	return &locationServiceImpl{
		store: s,
		cache: c,
	}
}

func (s *locationServiceImpl) SaveLocation(ctx context.Context, loc *model.Location) error {
	err := s.store.SaveLocation(ctx, loc)
	if err != nil {
		return err
	}
	s.cache.Set(loc.DeviceID, loc)
	return nil
}

func (s *locationServiceImpl) GetLastLocation(ctx context.Context, deviceID string) (*model.Location, error) {
	if loc, found := s.cache.Get(deviceID); found {
		return loc, nil
	}

	loc, err := s.store.GetLastLocation(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if loc == nil {
		return nil, nil
	}

	s.cache.Set(deviceID, loc)
	return loc, nil
}

func (s *locationServiceImpl) GetLastLocationsBulk(ctx context.Context, deviceIDs []string) ([]*model.Location, error) {
	if len(deviceIDs) == 0 {
		return []*model.Location{}, nil
	}

	results := make([]*model.Location, len(deviceIDs))
	deviceIDsToFetchFromRedis := []string{}
	redisIndexes := []int{}

	for i, deviceID := range deviceIDs {
		if loc, found := s.cache.Get(deviceID); found {
			results[i] = loc
		} else {
			deviceIDsToFetchFromRedis = append(deviceIDsToFetchFromRedis, deviceID)
			redisIndexes = append(redisIndexes, i)
		}
	}

	if len(deviceIDsToFetchFromRedis) > 0 {
		redisLocations, err := s.store.GetLastLocationsBulk(ctx, deviceIDsToFetchFromRedis)
		if err != nil {
			return nil, err
		}

		for i, loc := range redisLocations {
			originalIndex := redisIndexes[i]
			results[originalIndex] = loc
			if loc != nil {
				s.cache.Set(loc.DeviceID, loc)
			}
		}
	}

	return results, nil
}
