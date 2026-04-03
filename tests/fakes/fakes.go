// Package fakes provides in-memory implementations of the store interfaces.
//
// These are used exclusively in tests.  They live in an internal test-helper
// package so every test file can import them without duplicating code.
//
// None of these types are goroutine-safe; tests run serially inside
// httptest.Server, so a mutex is not needed.
package fakes

import (
	"context"
	"errors"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
)

// ---- RegistrationStore fake ------------------------------------------------

// RegistrationStore is an in-memory RegistrationStore.
type RegistrationStore struct {
	data map[string]models.Registration
	// Err, if non-nil, is returned by every method (simulates a DB failure).
	Err error
}

// NewRegistrationStore returns an empty fake store.
func NewRegistrationStore() *RegistrationStore {
	return &RegistrationStore{data: map[string]models.Registration{}}
}

func (s *RegistrationStore) Save(_ context.Context, reg models.Registration) error {
	if s.Err != nil {
		return s.Err
	}
	s.data[reg.ID] = reg
	return nil
}

func (s *RegistrationStore) Get(_ context.Context, id string) (models.Registration, error) {
	if s.Err != nil {
		return models.Registration{}, s.Err
	}
	r, ok := s.data[id]
	if !ok {
		return models.Registration{}, store.ErrNotFound
	}
	return r, nil
}

func (s *RegistrationStore) GetAll(_ context.Context) ([]models.Registration, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	out := make([]models.Registration, 0, len(s.data))
	for _, v := range s.data {
		out = append(out, v)
	}
	return out, nil
}

func (s *RegistrationStore) Update(_ context.Context, reg models.Registration) error {
	if s.Err != nil {
		return s.Err
	}
	if _, ok := s.data[reg.ID]; !ok {
		return store.ErrNotFound
	}
	s.data[reg.ID] = reg
	return nil
}

func (s *RegistrationStore) Delete(_ context.Context, id string) error {
	if s.Err != nil {
		return s.Err
	}
	if _, ok := s.data[id]; !ok {
		return store.ErrNotFound
	}
	delete(s.data, id)
	return nil
}

// Seed is a test helper: it inserts r into the store and returns its ID.
func (s *RegistrationStore) Seed(r models.Registration) string {
	s.data[r.ID] = r
	return r.ID
}

// ---- NotificationStore fake ------------------------------------------------

// NotificationStore is an in-memory NotificationStore.
type NotificationStore struct {
	data map[string]models.Notification
	Err  error
}

// NewNotificationStore returns an empty fake store.
func NewNotificationStore() *NotificationStore {
	return &NotificationStore{data: map[string]models.Notification{}}
}

func (s *NotificationStore) Save(_ context.Context, n models.Notification) error {
	if s.Err != nil {
		return s.Err
	}
	s.data[n.ID] = n
	return nil
}

func (s *NotificationStore) Get(_ context.Context, id string) (models.Notification, error) {
	if s.Err != nil {
		return models.Notification{}, s.Err
	}
	n, ok := s.data[id]
	if !ok {
		return models.Notification{}, store.ErrNotFound
	}
	return n, nil
}

func (s *NotificationStore) GetAll(_ context.Context) ([]models.Notification, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	out := make([]models.Notification, 0, len(s.data))
	for _, v := range s.data {
		out = append(out, v)
	}
	return out, nil
}

func (s *NotificationStore) GetByCountry(_ context.Context, isoCode string) ([]models.Notification, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	var out []models.Notification
	for _, v := range s.data {
		if v.Country == isoCode {
			out = append(out, v)
		}
	}
	return out, nil
}

func (s *NotificationStore) Delete(_ context.Context, id string) error {
	if s.Err != nil {
		return s.Err
	}
	if _, ok := s.data[id]; !ok {
		return store.ErrNotFound
	}
	delete(s.data, id)
	return nil
}

func (s *NotificationStore) Count(_ context.Context) (int, error) {
	if s.Err != nil {
		return 0, s.Err
	}
	return len(s.data), nil
}

// Seed inserts n and returns its ID.
func (s *NotificationStore) Seed(n models.Notification) string {
	s.data[n.ID] = n
	return n.ID
}

// ---- AuthStore fake --------------------------------------------------------

// AuthStore is an in-memory AuthStore.
type AuthStore struct {
	data map[string]models.AuthKey
	Err  error
}

// NewAuthStore returns an empty fake auth store.
func NewAuthStore() *AuthStore {
	return &AuthStore{data: map[string]models.AuthKey{}}
}

func (s *AuthStore) Save(_ context.Context, key models.AuthKey) error {
	if s.Err != nil {
		return s.Err
	}
	s.data[key.Key] = key
	return nil
}

func (s *AuthStore) GetByKey(_ context.Context, key string) (models.AuthKey, error) {
	if s.Err != nil {
		return models.AuthKey{}, s.Err
	}
	ak, ok := s.data[key]
	if !ok {
		return models.AuthKey{}, store.ErrNotFound
	}
	return ak, nil
}

func (s *AuthStore) Revoke(_ context.Context, key string) error {
	if s.Err != nil {
		return s.Err
	}
	ak, ok := s.data[key]
	if !ok {
		return store.ErrNotFound
	}
	ak.Revoked = true
	s.data[key] = ak
	return nil
}

// Seed inserts an AuthKey directly, bypassing any validation.
func (s *AuthStore) Seed(ak models.AuthKey) {
	s.data[ak.Key] = ak
}

// ---- sentinel errors -------------------------------------------------------

// ErrInternal can be assigned to Err fields to simulate store failures.
var ErrInternal = errors.New("fake: internal error")