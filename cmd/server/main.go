// EnvDash server entry point.
// Wires all dependencies (Firestore, upstream API clients, services, handlers)
// and starts the HTTP server on the configured port.

package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/cache"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/clients"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/config"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/router"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/webhooks"
)

func main() {
	ctx := context.Background()

	// Load configuration from environment variables.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Connect to Firestore. All four stores share the same client.
	fsClient, err := store.NewFirestoreClient(ctx, cfg)
	if err != nil {
		log.Fatalf("firestore: %v", err)
	}
	defer fsClient.Close()

	// Firestore-backed stores for each domain.
	regStore := store.NewRegistrationStore(fsClient)
	notifStore := store.NewNotificationStore(fsClient)
	cacheStore := store.NewCacheStore(fsClient)
	authStore := store.NewAuthStore(fsClient)

	// Single HTTP client shared by all upstream API clients.
	// 10-second timeout prevents slow upstreams from blocking indefinitely.
	upstreamClient := &http.Client{Timeout: 10 * time.Second}

	// Upstream API clients each wraps one external service.
	countriesClient := clients.NewCountriesClient(cfg.CountriesAPIURL, upstreamClient)
	meteoClient := clients.NewMeteoClient(cfg.OpenMeteoURL, upstreamClient)
	nominatimClient := clients.NewNominatimClient(cfg.NominatimURL, upstreamClient)
	openAQClient := clients.NewOpenAQClient(cfg.OpenAQURL, cfg.OpenAQAPIKey, upstreamClient)
	currencyClient := clients.NewCurrencyClient(cfg.CurrencyAPIURL, upstreamClient)

	// Cache manager wraps the Firestore cache store with TTL-based helpers.
	cacheMgr := cache.NewManager(cacheStore)

	// Dispatcher fires webhook POSTs for lifecycle and threshold events.
	// nil httpClient means the dispatcher uses its own default 5 second client.
	dispatcher := webhooks.NewDispatcher(notifStore, nil)

	// Services contain all business logic.
	regSvc := service.NewRegistrationService(regStore, dispatcher)
	notifSvc := service.NewNotificationService(notifStore)
	dashSvc := service.NewDashboardService(service.DashboardDeps{
		RegStore:   regStore,
		NotifStore: notifStore,
		CacheMgr:   cacheMgr,
		Countries:  countriesClient,
		Meteo:      meteoClient,
		Nominatim:  nominatimClient,
		OpenAQ:     openAQClient,
		Currency:   currencyClient,
		Dispatcher: dispatcher,
	})
	// WithKey variant passes the OpenAQ API key to the status probe so it
	// receives 200 instead of 401 when checking upstream availability.
	statusSvc := service.NewStatusServiceWithKey(
		cfg.CountriesAPIURL,
		cfg.OpenMeteoURL,
		cfg.OpenAQURL,
		cfg.NominatimURL,
		cfg.CurrencyAPIURL,
		cfg.OpenAQAPIKey,
		notifStore,
		cfg.APIVersion,
	)

	// Handlers translate HTTP requests into service calls.
	regHandler := handlers.NewRegistrationHandler(regSvc)
	dashHandler := handlers.NewDashboardHandler(dashSvc)
	notifHandler := handlers.NewNotificationHandler(notifSvc)
	statusHandler := handlers.NewStatusHandler(statusSvc)
	authHandler := handlers.NewAuthHandler(authStore)

	// Router wires all routes and wraps the mux with auth middleware.
	mux := router.New(regHandler, dashHandler, notifHandler, statusHandler, authHandler, authStore)

	addr := ":" + cfg.Port
	log.Printf("starting envdash on %s (version %s)", addr, cfg.APIVersion)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}
