// Package models contains all shared data structures used in the project.
//
// Notes:
// - Structs stored in Firestore use matching json/firestore tags.
// - Request structs are separated from stored structs (no ID/timestamp from client).
// - Pointer fields are used to omit disabled dashboard fields (omitempty).
// - Timestamp format used everywhere: "20060102 15:04".
package models

// TimestampFormat defines the standard time format used in responses.
const TimestampFormat = "20060102 15:04"

// Firestore collections

const (
	CollectionRegistrations = "registrations"
	CollectionNotifications = "notifications"
	CollectionCache         = "cache"
	CollectionAuthKeys      = "auth_keys"
)

// - - - Registration - - -

// RegistrationFeatures defines which dashboard fields are enabled.
type RegistrationFeatures struct {
	Temperature      bool     `json:"temperature" firestore:"temperature"`
	Precipitation    bool     `json:"precipitation" firestore:"precipitation"`
	AirQuality       bool     `json:"airQuality" firestore:"airQuality"`
	Capital          bool     `json:"capital" firestore:"capital"`
	Coordinates      bool     `json:"coordinates" firestore:"coordinates"`
	Population       bool     `json:"population" firestore:"population"`
	Area             bool     `json:"area" firestore:"area"`
	TargetCurrencies []string `json:"targetCurrencies" firestore:"targetCurrencies"`
}

// Registration is the stored configuration in Firestore.
type Registration struct {
	ID         string               `json:"id" firestore:"id"`
	Country    string               `json:"country" firestore:"country"`
	ISOCode    string               `json:"isoCode" firestore:"isoCode"`
	Features   RegistrationFeatures `json:"features" firestore:"features"`
	LastChange string               `json:"lastChange" firestore:"lastChange"`
}

// RegistrationRequest is used for POST/PUT (no ID or timestamp).
type RegistrationRequest struct {
	Country  string               `json:"country"`
	ISOCode  string               `json:"isoCode"`
	Features RegistrationFeatures `json:"features"`
}

// - - - Dashboard - - -

// AirQualityReading contains aggregated PM values and AQI level.
type AirQualityReading struct {
	PM25  float64 `json:"pm25"`
	PM10  float64 `json:"pm10"`
	Level string  `json:"level"`
}

// Coordinates represents a geographic point.
type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// DashboardFeatures contains live data values.
// Fields are pointers so disabled features are omitted (omitempty).
type DashboardFeatures struct {
	Temperature      *float64           `json:"temperature,omitempty"`
	Precipitation    *float64           `json:"precipitation,omitempty"`
	AirQuality       *AirQualityReading `json:"airQuality,omitempty"`
	Capital          *string            `json:"capital,omitempty"`
	Coordinates      *Coordinates       `json:"coordinates,omitempty"`
	Population       *int64             `json:"population,omitempty"`
	Area             *float64           `json:"area,omitempty"`
	TargetCurrencies map[string]float64 `json:"targetCurrencies,omitempty"`
}

// DashboardResponse is returned by GET /dashboards/{id}.
type DashboardResponse struct {
	Country       string            `json:"country"`
	ISOCode       string            `json:"isoCode"`
	Features      DashboardFeatures `json:"features"`
	LastRetrieval string            `json:"lastRetrieval"`
}

// - - - Notifications - - -

// EventType defines webhook event types.
type EventType string

const (
	EventRegister  EventType = "REGISTER"
	EventChange    EventType = "CHANGE"
	EventDelete    EventType = "DELETE"
	EventInvoke    EventType = "INVOKE"
	EventThreshold EventType = "THRESHOLD"
)

// ThresholdConfig defines a threshold condition for alerts.
type ThresholdConfig struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator" firestore:"operator"`
	Value    float64 `json:"value" firestore:"value"`
}

// Notification is a stored webhook registration.
type Notification struct {
	ID        string           `json:"id" firestore:"id"`
	URL       string           `json:"url" firestore:"url"`
	Country   string           `json:"country" firestore:"country"`
	Event     EventType        `json:"event" firestore:"event"`
	Threshold *ThresholdConfig `json:"threshold,omitempty" firestore:"threshold"`
}

// NotificationRequest is used for POST /notifications/.
type NotificationRequest struct {
	URL       string           `json:"url"`
	Country   string           `json:"country"`
	Event     EventType        `json:"event"`
	Threshold *ThresholdConfig `json:"threshold,omitempty"`
}

// - - -  Webhook payloads - - -

// WebhookPayload is sent for lifecycle events.
type WebhookPayload struct {
	ID      string    `json:"id"`
	Country string    `json:"country"`
	Event   EventType `json:"event"`
	Time    string    `json:"time"`
}

// ThresholdDetails describes a triggered threshold.
type ThresholdDetails struct {
	Field         string  `json:"field"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	MeasuredValue float64 `json:"measuredValue"`
}

// ThresholdWebhookPayload is sent for THRESHOLD events.
type ThresholdWebhookPayload struct {
	ID      string           `json:"id"`
	Country string           `json:"country"`
	Event   EventType        `json:"event"`
	Time    string           `json:"time"`
	Details ThresholdDetails `json:"details"`
}

// - - -  Cache - - -

// CacheEntry stores cached API responses with TTL.
type CacheEntry struct {
	Key        string `json:"key" firestore:"key"`
	Data       string `json:"data" firestore:"data"`         // JSON string
	CachedAt   string `json:"cachedAt" firestore:"cachedAt"` // timestamp
	TTLSeconds int64  `json:"ttlSeconds" firestore:"ttlSeconds"`
}

// - - - Auth - - -

// AuthKey represents an API key stored in Firestore.
type AuthKey struct {
	Key       string `json:"key" firestore:"key"`
	Name      string `json:"name" firestore:"name"`
	Email     string `json:"email" firestore:"email"`
	CreatedAt string `json:"createdAt" firestore:"createdAt"`
	Revoked   bool   `json:"revoked" firestore:"revoked"`
}

// AuthRequest is used for POST /auth/.
type AuthRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// AuthResponse is returned after creating an API key.
type AuthResponse struct {
	Key       string `json:"key"`
	CreatedAt string `json:"createdAt"`
}

// - - - Status - - -

// StatusResponse is returned by GET /status/.
type StatusResponse struct {
	CountriesAPI   int    `json:"countries_api"`
	MeteoAPI       int    `json:"meteo_api"`
	OpenAQAPI      int    `json:"openaq_api"`
	NominatimAPI   int    `json:"nominatim_api"`
	CurrencyAPI    int    `json:"currency_api"`
	NotificationDB int    `json:"notification_db"`
	Webhooks       int    `json:"webhooks"`
	Version        string `json:"version"`
	Uptime         int64  `json:"uptime"` // seconds
}
