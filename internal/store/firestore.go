// Package store provides Firestore-backed repositories.
//
// Each domain (registrations, notifications, cache, auth) has its own file.
// This file sets up the shared Firestore client used by all repositories.
//
// The Firestore client is passed explicitly (not global) to keep dependencies
// clear and make testing easier.
package store

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/config"
	"google.golang.org/api/option"
)

// NewFirestoreClient creates a Firestore client using the application config.
// The caller must close the client on shutdown.
//
// If FirebaseCredentialsFile is set, it is used.
// Otherwise, Application Default Credentials are used.
func NewFirestoreClient(ctx context.Context, cfg *config.Config) (*firestore.Client, error) {
	var appConfig *firebase.Config
	var opts []option.ClientOption

	appConfig = &firebase.Config{
		ProjectID: cfg.FirebaseProjectID,
	}

	if cfg.FirebaseCredentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.FirebaseCredentialsFile))
	}

	app, err := firebase.NewApp(ctx, appConfig, opts...)
	if err != nil {
		return nil, fmt.Errorf("initialising Firebase app: %w", err)
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialising Firestore client: %w", err)
	}

	return client, nil
}
