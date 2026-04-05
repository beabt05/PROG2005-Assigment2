package store

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NotificationStore defines the interface for notification persistence.
type NotificationStore interface {
	Save(ctx context.Context, n models.Notification) error
	Get(ctx context.Context, id string) (models.Notification, error)
	GetAll(ctx context.Context) ([]models.Notification, error)
	// GetByCountry returns all notifications for a specific ISO country code.
	// Used by the webhook dispatcher to find which webhooks to fire.
	GetByCountry(ctx context.Context, isoCode string) ([]models.Notification, error)
	Delete(ctx context.Context, id string) error
	// Count returns the total number of notification documents.
	// Used by the status endpoint.
	Count(ctx context.Context) (int, error)
}

type firestoreNotificationStore struct {
	client *firestore.Client
}

// NewNotificationStore creates a Firestore-backed NotificationStore.
func NewNotificationStore(client *firestore.Client) NotificationStore {
	return &firestoreNotificationStore{client: client}
}

func (s *firestoreNotificationStore) Save(ctx context.Context, n models.Notification) error {
	_, err := s.client.
		Collection(models.CollectionNotifications).
		Doc(n.ID).
		Set(ctx, n)
	if err != nil {
		return fmt.Errorf("save notification %s: %w", n.ID, err)
	}
	return nil
}

func (s *firestoreNotificationStore) Get(ctx context.Context, id string) (models.Notification, error) {
	doc, err := s.client.
		Collection(models.CollectionNotifications).
		Doc(id).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return models.Notification{}, ErrNotFound
		}
		return models.Notification{}, fmt.Errorf("get notification %s: %w", id, err)
	}

	var n models.Notification
	if err := doc.DataTo(&n); err != nil {
		return models.Notification{}, fmt.Errorf("decode notification %s: %w", id, err)
	}
	return n, nil
}

func (s *firestoreNotificationStore) GetAll(ctx context.Context) ([]models.Notification, error) {
	docs, err := s.client.
		Collection(models.CollectionNotifications).
		Documents(ctx).
		GetAll()
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}

	result := make([]models.Notification, 0, len(docs))
	for _, doc := range docs {
		var n models.Notification
		if err := doc.DataTo(&n); err != nil {
			continue
		}
		result = append(result, n)
	}
	return result, nil
}

// GetByCountry queries notifications by ISO country code.
// Assumption: country field in Firestore stores the ISO code (e.g. "NO").
func (s *firestoreNotificationStore) GetByCountry(ctx context.Context, isoCode string) ([]models.Notification, error) {
	docs, err := s.client.
		Collection(models.CollectionNotifications).
		Where("country", "==", isoCode).
		Documents(ctx).
		GetAll()
	if err != nil {
		return nil, fmt.Errorf("get notifications by country %s: %w", isoCode, err)
	}

	result := make([]models.Notification, 0, len(docs))
	for _, doc := range docs {
		var n models.Notification
		if err := doc.DataTo(&n); err != nil {
			continue
		}
		result = append(result, n)
	}
	return result, nil
}

func (s *firestoreNotificationStore) Delete(ctx context.Context, id string) error {
	_, err := s.client.
		Collection(models.CollectionNotifications).
		Doc(id).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return ErrNotFound
		}
		return fmt.Errorf("check notification %s: %w", id, err)
	}

	_, err = s.client.
		Collection(models.CollectionNotifications).
		Doc(id).
		Delete(ctx)
	if err != nil {
		return fmt.Errorf("delete notification %s: %w", id, err)
	}
	return nil
}

func (s *firestoreNotificationStore) Count(ctx context.Context) (int, error) {
	docs, err := s.client.
		Collection(models.CollectionNotifications).
		Documents(ctx).
		GetAll()
	if err != nil {
		return 0, fmt.Errorf("count notifications: %w", err)
	}
	return len(docs), nil
}
