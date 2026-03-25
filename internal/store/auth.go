package store

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthStore defines the interface for API key persistence.
type AuthStore interface {
	Save(ctx context.Context, key models.AuthKey) error
	GetByKey(ctx context.Context, key string) (models.AuthKey, error)
	Revoke(ctx context.Context, key string) error
}

type firestoreAuthStore struct {
	client *firestore.Client
}

// NewAuthStore creates a Firestore-backed AuthStore.
func NewAuthStore(client *firestore.Client) AuthStore {
	return &firestoreAuthStore{client: client}
}

func (s *firestoreAuthStore) Save(ctx context.Context, key models.AuthKey) error {
	_, err := s.client.
		Collection(models.CollectionAuthKeys).
		Doc(key.Key).
		Set(ctx, key)
	if err != nil {
		return fmt.Errorf("save auth key: %w", err)
	}
	return nil
}

// GetByKey retrieves an auth key record by the key string itself.
// Returns ErrNotFound if the key does not exist.
func (s *firestoreAuthStore) GetByKey(ctx context.Context, key string) (models.AuthKey, error) {
	doc, err := s.client.
		Collection(models.CollectionAuthKeys).
		Doc(key).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return models.AuthKey{}, ErrNotFound
		}
		return models.AuthKey{}, fmt.Errorf("get auth key: %w", err)
	}

	var ak models.AuthKey
	if err := doc.DataTo(&ak); err != nil {
		return models.AuthKey{}, fmt.Errorf("decode auth key: %w", err)
	}
	return ak, nil
}

// Revoke marks an auth key as revoked without deleting it.
// This preserves an audit trail of issued keys.
func (s *firestoreAuthStore) Revoke(ctx context.Context, key string) error {
	_, err := s.client.
		Collection(models.CollectionAuthKeys).
		Doc(key).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return ErrNotFound
		}
		return fmt.Errorf("check auth key: %w", err)
	}

	_, err = s.client.
		Collection(models.CollectionAuthKeys).
		Doc(key).
		Update(ctx, []firestore.Update{
			{Path: "revoked", Value: true},
		})
	if err != nil {
		return fmt.Errorf("revoke auth key: %w", err)
	}
	return nil
}
