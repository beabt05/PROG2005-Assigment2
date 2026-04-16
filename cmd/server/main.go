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

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	fsClient, err := store.NewFirestoreClient(ctx, cfg)
	if err != nil {
		log.Fatalf("firestore: %v", err)
	}
	defer fsClient.Close()

	regStore := store.NewRegistrationStore(fsClient)
	notifStore := store.NewNotificationStore(fsClient)
	cacheStore := store.NewCacheStore(fsClient)
	authStore := store.NewAuthStore(fsClient)

	upstreamClient := &http.Client{Timeout: 10 * time.Second}

	countriesClient := clients.NewCountriesClient(cfg.CountriesAPIURL, upstreamClient)
	meteoClient := clients.NewMeteoClient(cfg.OpenMeteoURL, upstreamClient)
	nominatimClient := clients.NewNominatimClient(cfg.NominatimURL, upstreamClient)
	openAQClient := clients.NewOpenAQClient(cfg.OpenAQURL, cfg.OpenAQAPIKey, upstreamClient)
	currencyClient := clients.NewCurrencyClient(cfg.CurrencyAPIURL, upstreamClient)

	cacheMgr := cache.NewManager(cacheStore)

	dispatcher := webhooks.NewDispatcher(notifStore, nil)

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
	regHandler := handlers.NewRegistrationHandler(regSvc)
	dashHandler := handlers.NewDashboardHandler(dashSvc)
	notifHandler := handlers.NewNotificationHandler(notifSvc)
	statusHandler := handlers.NewStatusHandler(statusSvc)
	authHandler := handlers.NewAuthHandler(authStore)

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
