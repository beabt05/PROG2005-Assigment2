package store

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/firestore"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrNotFound is returned when a document does not exist.
// Used so higher layers don’t depend on Firestore-specific errors.
var ErrNotFound = errors.New("document not found")

// RegistrationStore defines persistence operations for registrations.
// Using an interface allows easy testing with mocks/fakes.
type RegistrationStore interface {
	Save(ctx context.Context, reg models.Registration) error
	Get(ctx context.Context, id string) (models.Registration, error)
	GetAll(ctx context.Context) ([]models.Registration, error)
	Update(ctx context.Context, reg models.Registration) error
	Delete(ctx context.Context, id string) error
}

// firestoreRegistrationStore is the Firestore implementation.
type firestoreRegistrationStore struct {
	client *firestore.Client
}

// NewRegistrationStore creates a new Firestore-backed store.
func NewRegistrationStore(client *firestore.Client) RegistrationStore {
	return &firestoreRegistrationStore{client: client}
}

// Save stores a new registration using its ID as document key.
func (s *firestoreRegistrationStore) Save(ctx context.Context, reg models.Registration) error {
	_, err := s.client.
		Collection(models.CollectionRegistrations).
		Doc(reg.ID).
		Set(ctx, reg)
	if err != nil {
		return fmt.Errorf("save registration %s: %w", reg.ID, err)
	}
	return nil
}

// Get returns a registration by ID.
// Returns ErrNotFound if it does not exist.
func (s *firestoreRegistrationStore) Get(ctx context.Context, id string) (models.Registration, error) {
	doc, err := s.client.
		Collection(models.CollectionRegistrations).
		Doc(id).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return models.Registration{}, ErrNotFound
		}
		return models.Registration{}, fmt.Errorf("get registration %s: %w", id, err)
	}

	var reg models.Registration
	if err := doc.DataTo(&reg); err != nil {
		return models.Registration{}, fmt.Errorf("decode registration %s: %w", id, err)
	}
	return reg, nil
}

// GetAll returns all registrations.
// Returns an empty slice if none exist.
func (s *firestoreRegistrationStore) GetAll(ctx context.Context) ([]models.Registration, error) {
	docs, err := s.client.
		Collection(models.CollectionRegistrations).
		Documents(ctx).
		GetAll()
	if err != nil {
		return nil, fmt.Errorf("list registrations: %w", err)
	}

	result := make([]models.Registration, 0, len(docs))
	for _, doc := range docs {
		var reg models.Registration
		if err := doc.DataTo(&reg); err != nil {
			// Skip invalid documents instead of failing the whole request
			continue
		}
		result = append(result, reg)
	}
	return result, nil
}

// Update replaces an existing registration.
// Returns ErrNotFound if it does not exist.
func (s *firestoreRegistrationStore) Update(ctx context.Context, reg models.Registration) error {
	// Check existence first to return proper 404
	_, err := s.client.
		Collection(models.CollectionRegistrations).
		Doc(reg.ID).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return ErrNotFound
		}
		return fmt.Errorf("check registration %s: %w", reg.ID, err)
	}

	_, err = s.client.
		Collection(models.CollectionRegistrations).
		Doc(reg.ID).
		Set(ctx, reg)
	if err != nil {
		return fmt.Errorf("update registration %s: %w", reg.ID, err)
	}
	return nil
}

// Delete removes a registration.
// Returns ErrNotFound if it does not exist.
func (s *firestoreRegistrationStore) Delete(ctx context.Context, id string) error {
	// Check existence first to return proper 404
	_, err := s.client.
		Collection(models.CollectionRegistrations).
		Doc(id).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return ErrNotFound
		}
		return fmt.Errorf("check registration %s: %w", id, err)
	}

	_, err = s.client.
		Collection(models.CollectionRegistrations).
		Doc(id).
		Delete(ctx)
	if err != nil {
		return fmt.Errorf("delete registration %s: %w", id, err)
	}
	return nil
}
