package cache

import (
	"time"

	"location_tracker/internal/model"

	"github.com/patrickmn/go-cache"
)

type LocationCache interface {
	Set(deviceID string, loc *model.Location)
	Get(deviceID string) (*model.Location, bool)
	Delete(deviceID string)
}

type goCacheImpl struct {
	cache *cache.Cache
	ttl   time.Duration
}

func NewLocationCache(defaultExpiration, cleanupInterval time.Duration) LocationCache {
	return &goCacheImpl{
		cache: cache.New(defaultExpiration, cleanupInterval),
		ttl:   defaultExpiration,
	}
}

func (c *goCacheImpl) Set(deviceID string, loc *model.Location) {
	c.cache.Set(deviceID, loc, c.ttl)
}

func (c *goCacheImpl) Get(deviceID string) (*model.Location, bool) {
	if x, found := c.cache.Get(deviceID); found {
		if loc, ok := x.(*model.Location); ok {
			return loc, true
		}
	}
	return nil, false
}

func (c *goCacheImpl) Delete(deviceID string) {
	c.cache.Delete(deviceID)
}