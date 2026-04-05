// Package cache wraps store.CacheStore with typed read/write helpers.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
)

// Manager is a generic JSON-based cache on top of store.CacheStore.
type Manager struct {
	store store.CacheStore
}

// NewManager creates a Manager.
func NewManager(s store.CacheStore) *Manager {
	return &Manager{store: s}
}

// GetOrFetch returns a cached value for key, or calls fetch() to populate it.
// The fetched value is stored with the given TTL.
func GetOrFetch[T any](ctx context.Context, mgr *Manager, key string, ttl time.Duration, fetch func() (T, error)) (T, error) {
	raw, err := mgr.store.Get(ctx, key)
	if err == nil {
		var val T
		if jsonErr := json.Unmarshal([]byte(raw), &val); jsonErr == nil {
			return val, nil
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		_ = err
	}

	val, fetchErr := fetch()
	if fetchErr != nil {
		var zero T
		return zero, fetchErr
	}

	go func() {
		data, marshalErr := json.Marshal(val)
		if marshalErr != nil {
			return
		}
		_ = mgr.store.Set(context.Background(), key, string(data), ttl)
	}()

	return val, nil
}

// Invalidate overwrites a cache entry with an expired TTL.
func (m *Manager) Invalidate(ctx context.Context, key string) error {
	return m.store.Set(ctx, key, "", time.Nanosecond)
}

// CacheKeyCountry builds a cache key for country metadata.
func CacheKeyCountry(isoCode string) string {
	return fmt.Sprintf("country:%s", isoCode)
}

// CacheKeyWeather builds a cache key for weather data.
func CacheKeyWeather(isoCode string) string {
	return fmt.Sprintf("weather:%s", isoCode)
}

// CacheKeyAirQuality builds a cache key for air quality data.
func CacheKeyAirQuality(isoCode string) string {
	return fmt.Sprintf("airquality:%s", isoCode)
}

// CacheKeyCurrency builds a cache key for currency rates.
func CacheKeyCurrency(base string, targets []string) string {
	key := fmt.Sprintf("currency:%s", base)
	for _, t := range targets {
		key += ":" + t
	}
	return key
}
