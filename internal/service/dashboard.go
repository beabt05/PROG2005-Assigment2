package service

import (
	"context"
	"log"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/cache"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/clients"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/webhooks"
)

const (
	ttlCountry    = 24 * time.Hour
	ttlWeather    = 1 * time.Hour
	ttlAirQuality = 30 * time.Minute
	ttlCurrency   = 2 * time.Hour
)

// DashboardService assembles dashboard responses.
type DashboardService struct {
	regStore   store.RegistrationStore
	notifStore store.NotificationStore
	cacheMgr   *cache.Manager
	countries  *clients.CountriesClient
	meteo      *clients.MeteoClient
	nominatim  *clients.NominatimClient
	openaq     *clients.OpenAQClient
	currency   *clients.CurrencyClient
	dispatcher *webhooks.Dispatcher
}

// DashboardDeps bundles all dependencies for the constructor.
type DashboardDeps struct {
	RegStore   store.RegistrationStore
	NotifStore store.NotificationStore
	CacheMgr   *cache.Manager
	Countries  *clients.CountriesClient
	Meteo      *clients.MeteoClient
	Nominatim  *clients.NominatimClient
	OpenAQ     *clients.OpenAQClient
	Currency   *clients.CurrencyClient
	Dispatcher *webhooks.Dispatcher
}

// NewDashboardService creates a DashboardService.
func NewDashboardService(d DashboardDeps) *DashboardService {
	return &DashboardService{
		regStore:   d.RegStore,
		notifStore: d.NotifStore,
		cacheMgr:   d.CacheMgr,
		countries:  d.Countries,
		meteo:      d.Meteo,
		nominatim:  d.Nominatim,
		openaq:     d.OpenAQ,
		currency:   d.Currency,
		dispatcher: d.Dispatcher,
	}
}

// Get assembles a full dashboard response for the given registration ID.
func (svc *DashboardService) Get(ctx context.Context, id string) (models.DashboardResponse, error) {
	reg, err := svc.regStore.Get(ctx, id)
	if err != nil {
		return models.DashboardResponse{}, &NotFoundError{ID: id}
	}

	f := reg.Features

	needsCountry := f.Capital || f.Coordinates || f.Population || f.Area ||
		len(f.TargetCurrencies) > 0 || f.Temperature || f.Precipitation || f.AirQuality

	var countryInfo clients.CountryInfo
	if needsCountry {
		countryInfo, err = cache.GetOrFetch(ctx, svc.cacheMgr,
			cache.CacheKeyCountry(reg.ISOCode),
			ttlCountry,
			func() (clients.CountryInfo, error) {
				return svc.countries.GetByISO(ctx, reg.ISOCode)
			},
		)
		if err != nil {
			log.Printf("dashboard %s: country fetch failed: %v", id, err)
		}
	}

	lat := countryInfo.Coordinates[0]
	lon := countryInfo.Coordinates[1]

	needsCoords := f.Temperature || f.Precipitation || f.AirQuality
	if needsCoords && lat == 0 && lon == 0 && countryInfo.Capital != "" {
		geo, geoErr := svc.nominatim.GeocodeCapital(ctx, countryInfo.Capital, reg.ISOCode)
		if geoErr != nil {
			log.Printf("dashboard %s: nominatim geocode failed: %v", id, geoErr)
		} else {
			lat = geo.Lat
			lon = geo.Lon
		}
	}

	var weather clients.WeatherData
	if f.Temperature || f.Precipitation {
		weather, err = cache.GetOrFetch(ctx, svc.cacheMgr,
			cache.CacheKeyWeather(reg.ISOCode),
			ttlWeather,
			func() (clients.WeatherData, error) {
				return svc.meteo.GetWeather(ctx, lat, lon)
			},
		)
		if err != nil {
			log.Printf("dashboard %s: weather fetch failed: %v", id, err)
		}
	}

	var aq clients.AirQualityData
	if f.AirQuality {
		aq, err = cache.GetOrFetch(ctx, svc.cacheMgr,
			cache.CacheKeyAirQuality(reg.ISOCode),
			ttlAirQuality,
			func() (clients.AirQualityData, error) {
				return svc.openaq.GetAirQuality(ctx, lat, lon)
			},
		)
		if err != nil {
			log.Printf("dashboard %s: air quality fetch failed: %v", id, err)
		}
	}

	var rates map[string]float64
	if len(f.TargetCurrencies) > 0 && len(countryInfo.Currencies) > 0 {
		baseCurrency := countryInfo.Currencies[0]
		rates, err = cache.GetOrFetch(ctx, svc.cacheMgr,
			cache.CacheKeyCurrency(baseCurrency, f.TargetCurrencies),
			ttlCurrency,
			func() (map[string]float64, error) {
				return svc.currency.GetRates(ctx, baseCurrency, f.TargetCurrencies)
			},
		)
		if err != nil {
			log.Printf("dashboard %s: currency fetch failed: %v", id, err)
		}
	}

	features := models.DashboardFeatures{}

	if f.Temperature && weather.MeanTemperature != 0 {
		t := weather.MeanTemperature
		features.Temperature = &t
	}

	if f.Precipitation && weather.MeanPrecipitation != 0 {
		p := weather.MeanPrecipitation
		features.Precipitation = &p
	}

	if f.AirQuality && (aq.PM25 > 0 || aq.PM10 > 0) {
		level := DominantAQILevel(aq.PM25, aq.PM10)
		features.AirQuality = &models.AirQualityReading{
			PM25:  aq.PM25,
			PM10:  aq.PM10,
			Level: level,
		}
	}

	if f.Capital && countryInfo.Capital != "" {
		c := countryInfo.Capital
		features.Capital = &c
	}

	if f.Coordinates && (lat != 0 || lon != 0) {
		features.Coordinates = &models.Coordinates{
			Latitude:  lat,
			Longitude: lon,
		}
	}

	if f.Population && countryInfo.Population > 0 {
		p := countryInfo.Population
		features.Population = &p
	}

	if f.Area && countryInfo.Area > 0 {
		a := countryInfo.Area
		features.Area = &a
	}

	if len(rates) > 0 {
		features.TargetCurrencies = rates
	}

	dashResp := models.DashboardResponse{
		Country:       reg.Country,
		ISOCode:       reg.ISOCode,
		Features:      features,
		LastRetrieval: time.Now().Format(models.TimestampFormat),
	}

	svc.dispatcher.DispatchLifecycle(reg.ISOCode, models.EventInvoke, reg.ID)
	go svc.fireThresholdWebhooks(reg.ISOCode, weather, aq)

	return dashResp, nil
}

// fireThresholdWebhooks evaluates THRESHOLD conditions after a dashboard is built.
func (svc *DashboardService) fireThresholdWebhooks(isoCode string, weather clients.WeatherData, aq clients.AirQualityData) {
	ctx := context.Background()

	notifications, err := svc.notifStore.GetByCountry(ctx, isoCode)
	if err != nil {
		log.Printf("threshold dispatch: failed to load notifications for %s: %v", isoCode, err)
		return
	}

	measured := map[string]float64{
		"temperature":   weather.MeanTemperature,
		"precipitation": weather.MeanPrecipitation,
		"pm25":          aq.PM25,
		"pm10":          aq.PM10,
	}

	svc.dispatcher.DispatchThreshold(isoCode, notifications, measured)
}
