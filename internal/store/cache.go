package store

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CacheStore defines cache operations backed by Firestore.
type CacheStore interface {
	// Get returns cached data by key.
	// Returns ErrNotFound if missing or expired.
	Get(ctx context.Context, key string) (string, error)

	// Set stores data with a TTL.
	Set(ctx context.Context, key string, data string, ttl time.Duration) error

	// PurgeOlderThan deletes entries older than the given duration.
	PurgeOlderThan(ctx context.Context, age time.Duration) error
}

// firestoreCacheStore is the Firestore implementation.
type firestoreCacheStore struct {
	client *firestore.Client
}

// NewCacheStore creates a Firestore-backed CacheStore.
func NewCacheStore(client *firestore.Client) CacheStore {
	return &firestoreCacheStore{client: client}
}

// Get returns cached data.
// Expired entries are removed lazily.
func (s *firestoreCacheStore) Get(ctx context.Context, key string) (string, error) {
	doc, err := s.client.
		Collection(models.CollectionCache).
		Doc(sanitiseCacheKey(key)).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("get cache entry %s: %w", key, err)
	}

	var entry models.CacheEntry
	if err := doc.DataTo(&entry); err != nil {
		return "", fmt.Errorf("decode cache entry %s: %w", key, err)
	}

	// Check TTL
	cachedAt, err := time.Parse(time.RFC3339, entry.CachedAt)
	if err != nil {
		return "", ErrNotFound
	}

	expiresAt := cachedAt.Add(time.Duration(entry.TTLSeconds) * time.Second)
	if time.Now().After(expiresAt) {
		// Expired → delete and return not found
		_ = s.delete(context.Background(), key)
		return "", ErrNotFound
	}

	return entry.Data, nil
}

// Set writes a cache entry with a TTL.
func (s *firestoreCacheStore) Set(ctx context.Context, key string, data string, ttl time.Duration) error {
	entry := models.CacheEntry{
		Key:        key,
		Data:       data,
		CachedAt:   time.Now().UTC().Format(time.RFC3339),
		TTLSeconds: int64(ttl.Seconds()),
	}

	_, err := s.client.
		Collection(models.CollectionCache).
		Doc(sanitiseCacheKey(key)).
		Set(ctx, entry)
	if err != nil {
		return fmt.Errorf("set cache entry %s: %w", key, err)
	}
	return nil
}

// PurgeOlderThan removes old cache entries.
// TTL is still enforced on read; this keeps Firestore clean.
func (s *firestoreCacheStore) PurgeOlderThan(ctx context.Context, age time.Duration) error {
	cutoff := time.Now().UTC().Add(-age).Format(time.RFC3339)

	docs, err := s.client.
		Collection(models.CollectionCache).
		Where("cachedAt", "<", cutoff).
		Documents(ctx).
		GetAll()
	if err != nil {
		return fmt.Errorf("query stale cache entries: %w", err)
	}

	// Firestore batch limit is 500
	batch := s.client.Batch()
	count := 0
	for _, doc := range docs {
		batch.Delete(doc.Ref)
		count++
		if count == 500 {
			if _, err := batch.Commit(ctx); err != nil {
				return fmt.Errorf("purge cache batch: %w", err)
			}
			batch = s.client.Batch()
			count = 0
		}
	}
	if count > 0 {
		if _, err := batch.Commit(ctx); err != nil {
			return fmt.Errorf("purge cache final batch: %w", err)
		}
	}
	return nil
}

// delete removes a cache entry by key.
func (s *firestoreCacheStore) delete(ctx context.Context, key string) error {
	_, err := s.client.
		Collection(models.CollectionCache).
		Doc(sanitiseCacheKey(key)).
		Delete(ctx)
	return err
}

// sanitiseCacheKey replaces invalid characters in Firestore document IDs.
// Firestore does not allow '/', so it is replaced with '_'.
func sanitiseCacheKey(key string) string {
	safe := make([]byte, len(key))
	for i := 0; i < len(key); i++ {
		if key[i] == '/' {
			safe[i] = '_'
		} else {
			safe[i] = key[i]
		}
	}
	return string(safe)
}
