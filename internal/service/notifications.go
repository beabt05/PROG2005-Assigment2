package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"github.com/google/uuid"
)

// validThresholdFields are the fields that THRESHOLD webhooks may monitor.
var validThresholdFields = map[string]bool{
	"pm25":          true,
	"pm10":          true,
	"temperature":   true,
	"precipitation": true,
}

// validOperators are the comparison operators accepted for threshold events.
// Advanced: >= and <= are also supported.
var validOperators = map[string]bool{
	">":  true,
	"<":  true,
	">=": true,
	"<=": true,
}

// NotificationService handles business logic for webhook registrations.
type NotificationService struct {
	store store.NotificationStore
}

// NewNotificationService creates a NotificationService.
func NewNotificationService(s store.NotificationStore) *NotificationService {
	return &NotificationService{store: s}
}

// Create validates the request, generates an ID, and persists the notification.
func (svc *NotificationService) Create(ctx context.Context, req models.NotificationRequest) (models.Notification, error) {
	if err := validateNotificationRequest(req); err != nil {
		return models.Notification{}, err
	}

	n := models.Notification{
		ID:        uuid.NewString(),
		URL:       req.URL,
		Country:   strings.ToUpper(req.Country),
		Event:     req.Event,
		Threshold: req.Threshold,
	}

	if err := svc.store.Save(ctx, n); err != nil {
		return models.Notification{}, fmt.Errorf("save notification: %w", err)
	}

	return n, nil
}

// Get retrieves a single notification by ID.
func (svc *NotificationService) Get(ctx context.Context, id string) (models.Notification, error) {
	n, err := svc.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return models.Notification{}, &NotFoundError{ID: id}
		}
		return models.Notification{}, fmt.Errorf("get notification: %w", err)
	}
	return n, nil
}

// GetAll retrieves all notifications.
func (svc *NotificationService) GetAll(ctx context.Context) ([]models.Notification, error) {
	ns, err := svc.store.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	if ns == nil {
		ns = []models.Notification{}
	}
	return ns, nil
}

// Delete removes a notification.
func (svc *NotificationService) Delete(ctx context.Context, id string) error {
	if err := svc.store.Delete(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return &NotFoundError{ID: id}
		}
		return fmt.Errorf("delete notification: %w", err)
	}
	return nil
}

// GetByCountry returns all notifications registered for a given ISO country code.
// Used internally by the webhook dispatcher during dashboard retrieval.
func (svc *NotificationService) GetByCountry(ctx context.Context, isoCode string) ([]models.Notification, error) {
	ns, err := svc.store.GetByCountry(ctx, strings.ToUpper(isoCode))
	if err != nil {
		return nil, fmt.Errorf("get notifications by country: %w", err)
	}
	return ns, nil
}

// - - - Validation - - -

func validateNotificationRequest(req models.NotificationRequest) error {
	if strings.TrimSpace(req.URL) == "" {
		return &ValidationError{Message: "'url' is required"}
	}
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		return &ValidationError{Message: "'url' must begin with http:// or https://"}
	}
	if strings.TrimSpace(req.Country) == "" {
		return &ValidationError{Message: "'country' (ISO code) is required"}
	}

	switch req.Event {
	case models.EventRegister, models.EventChange, models.EventDelete,
		models.EventInvoke, models.EventThreshold:
		// valid
	default:
		return &ValidationError{
			Message: fmt.Sprintf("invalid event type %q; must be one of REGISTER, CHANGE, DELETE, INVOKE, THRESHOLD", req.Event),
		}
	}

	if req.Event == models.EventThreshold {
		if req.Threshold == nil {
			return &ValidationError{Message: "THRESHOLD event requires a 'threshold' object"}
		}
		if !validThresholdFields[req.Threshold.Field] {
			return &ValidationError{
				Message: fmt.Sprintf("invalid threshold field %q; must be one of pm25, pm10, temperature, precipitation", req.Threshold.Field),
			}
		}
		if !validOperators[req.Threshold.Operator] {
			return &ValidationError{
				Message: fmt.Sprintf("invalid threshold operator %q; must be one of >, <, >=, <=", req.Threshold.Operator),
			}
		}
	} else {
		// Non-threshold events must not include a threshold block.
		if req.Threshold != nil {
			return &ValidationError{Message: "'threshold' must only be set for THRESHOLD events"}
		}
	}

	return nil
}

// timestampNow returns the current time formatted with the project timestamp layout.
// Placed here as a convenience; used in services that need to record creation times.
func timestampNow() string {
	return time.Now().Format(models.TimestampFormat)
}
