// Package config loads application configuration from environment variables.
//
// All runtime configuration must come from environment variables so that the
// application can be deployed in Docker without rebuilding the image.

package config

import (
	"errors"
	"os"
	"strconv"
)

// Config holds all runtime configuration for the application.
type Config struct {
	// Port to listen on (default: 8080)
	Port string

	// FirebaseProjectID is the GCP project ID for Firestore.
	FirebaseProjectID string

	// FirebaseCredentialsFile is the path to the service account JSON key.
	// If empty, Application Default Credentials are used.
	FirebaseCredentialsFile string

	// OpenAQAPIKey is the free API key for the OpenAQ v3 API.
	OpenAQAPIKey string

	// Upstream API base URLs — overridable so tests can inject stub servers.
	CountriesAPIURL string
	CurrencyAPIURL  string

	// NominatimURL base URL for Nominatim (OSM).
	NominatimURL string

	// OpenMeteoURL base URL for Open-Meteo.
	OpenMeteoURL string

	// OpenAQURL base URL for OpenAQ.
	OpenAQURL string

	// CacheMaxAgeHours is how long cache entries are kept before purging.
	// Default: 48 hours.
	CacheMaxAgeHours int

	// APIVersion is reported in the /status/ response.
	APIVersion string
}

// Load reads configuration from environment variables.
// It returns an error if any required variable is missing.
func Load() (*Config, error) {
	cfg := &Config{
		Port:            getEnvOrDefault("PORT", "8080"),
		APIVersion:      getEnvOrDefault("API_VERSION", "v1"),
		CountriesAPIURL: getEnvOrDefault("COUNTRIES_API_URL", "http://129.241.150.113:8080/v3.1"),
		CurrencyAPIURL:  getEnvOrDefault("CURRENCY_API_URL", "http://129.241.150.113:9090/currency"),
		NominatimURL:    getEnvOrDefault("NOMINATIM_URL", "https://nominatim.openstreetmap.org"),
		OpenMeteoURL:    getEnvOrDefault("OPEN_METEO_URL", "https://api.open-meteo.com/v1"),
		OpenAQURL:       getEnvOrDefault("OPENAQ_URL", "https://api.openaq.org/v3"),
	}

	// Required: Firebase project ID
	cfg.FirebaseProjectID = os.Getenv("FIREBASE_PROJECT_ID")
	if cfg.FirebaseProjectID == "" {
		return nil, errors.New("FIREBASE_PROJECT_ID environment variable is required")
	}

	// Optional: credentials file (if not set, ADC is used)
	cfg.FirebaseCredentialsFile = os.Getenv("FIREBASE_CREDENTIALS_FILE")

	// Optional but recommended: OpenAQ API key
	cfg.OpenAQAPIKey = os.Getenv("OPENAQ_API_KEY")

	// Cache max age: parse or use default
	cacheAgeStr := getEnvOrDefault("CACHE_MAX_AGE_HOURS", "48")
	cacheAge, err := strconv.Atoi(cacheAgeStr)
	if err != nil || cacheAge <= 0 {
		return nil, errors.New("CACHE_MAX_AGE_HOURS must be a positive integer")
	}
	cfg.CacheMaxAgeHours = cacheAge

	return cfg, nil
}

// getEnvOrDefault returns an env value or a default if not set
func getEnvOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
