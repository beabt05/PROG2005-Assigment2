package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/webhooks"
	"github.com/google/uuid"
)

// RegistrationService handles business logic for dashboard configurations.
// It sits between the HTTP handler (which only deals with HTTP concerns)
// and the store (which only deals with Firestore persistence).
type RegistrationService struct {
	store      store.RegistrationStore
	dispatcher *webhooks.Dispatcher
}

// NewRegistrationService creates a RegistrationService.
func NewRegistrationService(s store.RegistrationStore, d *webhooks.Dispatcher) *RegistrationService {
	return &RegistrationService{store: s, dispatcher: d}
}

// Create validates the request, generates an ID and timestamp, persists the
// registration, and fires a REGISTER webhook.
func (svc *RegistrationService) Create(ctx context.Context, req models.RegistrationRequest) (models.Registration, error) {
	if err := validateRegistrationRequest(req); err != nil {
		return models.Registration{}, err
	}

	// Normalise: ensure ISOCode is uppercase.
	req.ISOCode = strings.ToUpper(req.ISOCode)

	reg := models.Registration{
		ID:         uuid.NewString(),
		Country:    req.Country,
		ISOCode:    req.ISOCode,
		Features:   req.Features,
		LastChange: time.Now().Format(models.TimestampFormat),
	}

	if err := svc.store.Save(ctx, reg); err != nil {
		return models.Registration{}, fmt.Errorf("save registration: %w", err)
	}

	// Fire REGISTER lifecycle webhook asynchronously.
	// We use the ISO code as the country identifier for webhook matching.
	svc.dispatcher.DispatchLifecycle(reg.ISOCode, models.EventRegister, reg.ID)

	return reg, nil
}

// Get retrieves a single registration by ID.
// Returns a ValidationError wrapping store.ErrNotFound when not found,
// so handlers can distinguish 404 from 500.
func (svc *RegistrationService) Get(ctx context.Context, id string) (models.Registration, error) {
	reg, err := svc.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return models.Registration{}, &NotFoundError{ID: id}
		}
		return models.Registration{}, fmt.Errorf("get registration: %w", err)
	}
	return reg, nil
}

// GetAll retrieves all registrations.
func (svc *RegistrationService) GetAll(ctx context.Context) ([]models.Registration, error) {
	regs, err := svc.store.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list registrations: %w", err)
	}
	// Return empty slice rather than nil so the JSON response is [] not null.
	if regs == nil {
		regs = []models.Registration{}
	}
	return regs, nil
}

// Update replaces a registration's fields, refreshes LastChange, and fires a CHANGE webhook.
func (svc *RegistrationService) Update(ctx context.Context, id string, req models.RegistrationRequest) (models.Registration, error) {
	if err := validateRegistrationRequest(req); err != nil {
		return models.Registration{}, err
	}

	req.ISOCode = strings.ToUpper(req.ISOCode)

	reg := models.Registration{
		ID:         id,
		Country:    req.Country,
		ISOCode:    req.ISOCode,
		Features:   req.Features,
		LastChange: time.Now().Format(models.TimestampFormat),
	}

	if err := svc.store.Update(ctx, reg); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return models.Registration{}, &NotFoundError{ID: id}
		}
		return models.Registration{}, fmt.Errorf("update registration: %w", err)
	}

	svc.dispatcher.DispatchLifecycle(reg.ISOCode, models.EventChange, reg.ID)

	return reg, nil
}

// Delete removes a registration and fires a DELETE webhook.
func (svc *RegistrationService) Delete(ctx context.Context, id string) error {
	// Fetch first so we have the ISO code for the webhook.
	reg, err := svc.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return &NotFoundError{ID: id}
		}
		return fmt.Errorf("get registration for delete: %w", err)
	}

	if err := svc.store.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete registration: %w", err)
	}

	svc.dispatcher.DispatchLifecycle(reg.ISOCode, models.EventDelete, reg.ID)

	return nil
}

// - - - Validation - - -

// ValidationError signals a client-side mistake (results in HTTP 400).
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// NotFoundError signals that a resource was not found (results in HTTP 404).
type NotFoundError struct {
	ID string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("resource %q not found", e.ID)
}

// validateRegistrationRequest checks that the request meets the spec rules:
//   - at least one of country or isoCode must be present
//   - isoCode, if given, must be exactly 2 uppercase letters
//   - targetCurrencies codes, if given, must be 3 uppercase letters each
func validateRegistrationRequest(req models.RegistrationRequest) error {
	if strings.TrimSpace(req.Country) == "" && strings.TrimSpace(req.ISOCode) == "" {
		return &ValidationError{Message: "at least one of 'country' or 'isoCode' must be provided"}
	}

	if req.ISOCode != "" {
		upper := strings.ToUpper(req.ISOCode)
		if len(upper) != 2 || !isAllAlpha(upper) {
			return &ValidationError{Message: "isoCode must be a 2-letter country code (e.g. 'NO')"}
		}
	}

	for _, code := range req.Features.TargetCurrencies {
		upper := strings.ToUpper(code)
		if len(upper) != 3 || !isAllAlpha(upper) {
			return &ValidationError{
				Message: fmt.Sprintf("invalid currency code %q: must be a 3-letter ISO 4217 code (e.g. 'EUR')", code),
			}
		}
	}

	return nil
}

// isAllAlpha returns true if every character in s is a letter.
func isAllAlpha(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}
