# Assignment 2 — Air Quality & Environment Dashboard Service

PROG2005 Cloud Technologies | Group Assignment 2

---

## Overview

This service provides a REST API for managing personalized environment dashboards that aggregate live data from multiple upstream sources. Users can register dashboard configurations tied to a geographic location and a set of thresholds, then retrieve populated dashboards with real-time air quality, weather, and currency data.

Key features:
- CRUD endpoints for dashboard registrations and webhook notifications
- Live data aggregation from Open-Meteo (weather), OpenAQ (air quality), REST Countries, Nominatim (geocoding), and a Currency API
- TTL-based Firestore caching to minimize outbound API calls
- Webhook dispatch on dashboard retrieval (`INVOKE`) and threshold breaches (`THRESHOLD`)
- Optional API key authentication middleware
- A `/status/` endpoint exposing upstream service health and service uptime

The backend is written in idiomatic Go and is designed to be deployed as a single Docker container on OpenStack SkyHigh.

---

## Group Members & Contributions

| Name | Primary Responsibilities |
|------|--------------------------|
| Abdul | Core backend foundation — project structure, domain models, Firestore repositories, CRUD handlers for registrations and notifications, router wiring, shared error helpers, config loading, testing, fixing and final integration pass |
| Beab  | Live data and aggregation — external API clients (Open-Meteo, OpenAQ, REST Countries, Nominatim, Currency API), dashboard service, caching strategy, AQI calculation, threshold evaluation, webhook dispatch, Git repository management and project documentation |
| Ife   | Testing and quality assurance — table-driven httptest suites, upstream service stubs, status endpoint, auth middleware, Dockerfile, deployment documentation |

---

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go                      # Entry point: config loading, Firestore init, router start
├── internal/
│   ├── cache/
│   │   └── manager.go                   # TTL-based cache manager
│   ├── clients/                         # External API clients
│   │   ├── countries.go                 # REST Countries integration
│   │   ├── currency.go                  # Currency API integration
│   │   ├── meteo.go                     # Open-Meteo weather integration
│   │   ├── nominatim.go                 # Nominatim geocoding integration
│   │   └── openaq.go                    # OpenAQ air quality integration
│   ├── config/
│   │   └── config.go                    # Environment variable loading
│   ├── handlers/                        # Thin HTTP handlers
│   │   ├── auth.go
│   │   ├── dashboards.go
│   │   ├── notifications.go
│   │   ├── registrations.go
│   │   └── status.go
│   ├── middleware/
│   │   └── auth.go                      # API key validation middleware
│   ├── models/
│   │   └── models.go                    # Shared domain structs
│   ├── router/
│   │   └── router.go                    # Route wiring and middleware application
│   ├── service/                         # Business logic
│   │   ├── aqi.go                       # AQI calculation
│   │   ├── dashboard.go                 # Aggregation, threshold evaluation, webhook dispatch
│   │   ├── notifications.go
│   │   ├── registrations.go
│   │   └── status.go                    # Uptime and upstream health probing
│   ├── store/                           # Firestore persistence layer
│   │   ├── auth.go
│   │   ├── cache.go
│   │   ├── firestore.go                 # Firestore client initialisation
│   │   ├── notifications.go
│   │   └── registrations.go
│   ├── utils/
│   │   └── httpjson.go                  # Shared JSON response/error helpers
│   └── webhooks/
│       └── dispatcher.go                # Webhook dispatch logic
├── tests/
│   ├── fakes/                           # In-memory fakes for store interfaces
│   ├── handlers/                        # Handler-level httptest suites
│   └── stubs/                           # Upstream API HTTP stubs
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

---

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PORT` | No | `8080` | Port the HTTP server listens on |
| `FIREBASE_PROJECT_ID` | **Yes** | — | Google Cloud / Firebase project ID used to initialise the Firestore client |
| `FIREBASE_CREDENTIALS_FILE` | No | — | Path to a service account JSON key file. If omitted, the client falls back to Application Default Credentials (ADC) |
| `OPENAQ_API_KEY` | No | — | API key for OpenAQ v3. Requests still succeed without a key but at a lower rate limit |
| `CACHE_MAX_AGE_HOURS` | No | `48` | Maximum age in hours for cached upstream responses before they are considered stale and re-fetched |

---

## Setup & Running Locally

### Prerequisites

- Go 1.22
- A Firebase / Firestore project (free tier is sufficient)
- A service account key file or Application Default Credentials configured

### Steps

```bash
# 1. Clone the repository
git clone https://git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2.git
cd assignment-2

# 2. Install dependencies
go mod download

# 3. Set required environment variables
export FIREBASE_PROJECT_ID=assigment2-prod
export FIREBASE_CREDENTIALS_FILE=/path/to/credentials.json
export CACHE_MAX_AGE_HOURS=48        # optional, defaults to 48
export OPENAQ_API_KEY=your-key       # optional

# 4. Run the server
go run ./cmd/server
```

The server starts on `http://localhost:8080` by default. You can verify it is running by hitting the status endpoint:

```bash
curl http://localhost:8080/envdash/v1/status/
```

---

## Docker Deployment

### Build and run locally

```bash
docker build -t dashboard-service .

docker run -p 8080:8080 \
  -e FIREBASE_PROJECT_ID=assigment2-prod \
  -e FIREBASE_CREDENTIALS_FILE=/app/credentials.json \
  -v /path/to/your/credentials.json:/app/credentials.json \
  dashboard-service
```

### Using docker-compose

```bash
docker-compose up --build
```

The `docker-compose.yml` mounts a local credentials file and sets all required environment variables.

### OpenStack SkyHigh deployment

1. Build and push the image to your container registry or transfer the image directly.
2. Set environment variables through the SkyHigh instance configuration panel or a secrets manager.
3. Expose the container port (`8080`) through the SkyHigh load balancer or security group rules.
4. The application is stateless — all state lives in Firestore — so horizontal scaling is safe.

---

## Deployed Service

The service is deployed on the course OpenStack SkyHigh instance and is accessible at:

**Base URL:** `http://10.212.169.230:8080/envdash/v1/`

You can verify the deployment is running with:

```bash
curl http://10.212.169.230:8080/envdash/v1/status/
```

---

## API Endpoints

All endpoints are prefixed with `/envdash/v1/`. All responses use `application/json`. Error responses follow a consistent envelope:

```json
{ "error": "missing API key: set the X-API-Key header" }
```

### Registrations

| Method | Path | Description | Status Codes |
|--------|------|-------------|--------------|
| `POST` | `/envdash/v1/registrations/` | Create a new dashboard registration | 201 Created / 400 Bad Request |
| `GET` | `/envdash/v1/registrations/` | List all registrations | 200 OK |
| `GET` | `/envdash/v1/registrations/{id}` | Get a single registration by ID | 200 OK / 404 Not Found |
| `PUT` | `/envdash/v1/registrations/{id}` | Replace a full registration configuration. Server updates `lastChange`. ID and timestamp must not be in the request body | 200 OK |
| `DELETE` | `/envdash/v1/registrations/{id}` | Delete a registration | 204 No Content |

### Notifications (Webhooks)

Valid event types: `REGISTER`, `CHANGE`, `DELETE`, `INVOKE`, `THRESHOLD`

For `THRESHOLD` events, the notification must include a `threshold` object with:
- `field`: one of `pm25`, `pm10`, `temperature`, `precipitation`
- `operator`: `>` or `<`
- `value`: the numeric threshold

| Method | Path | Description | Status Codes |
|--------|------|-------------|--------------|
| `POST` | `/envdash/v1/notifications/` | Register a webhook | 201 Created / 400 Bad Request |
| `GET` | `/envdash/v1/notifications/` | List all webhooks | 200 OK |
| `GET` | `/envdash/v1/notifications/{id}` | Get a single webhook by ID | 200 OK / 404 Not Found |
| `DELETE` | `/envdash/v1/notifications/{id}` | Delete a webhook | 204 No Content |

### Dashboards

Only individual retrieval is supported — no bulk retrieval — to minimise API load. Triggers `INVOKE` webhooks on every call and `THRESHOLD` webhooks where a monitored metric breaches its configured value.

| Method | Path | Description | Status Codes |
|--------|------|-------------|--------------|
| `GET` | `/envdash/v1/dashboards/{id}` | Retrieve a populated dashboard for the given registration ID | 200 OK / 404 Not Found |

### Status

Always publicly accessible — no API key required.

| Method | Path | Description | Status Codes |
|--------|------|-------------|--------------|
| `GET` | `/envdash/v1/status/` | Returns upstream service health and service metadata | 200 OK / 500 if critical dependency is down |

Example response:
```json
{
  "countries_api": 200,
  "meteo_api": 200,
  "openaq_api": 200,
  "nominatim_api": 200,
  "currency_api": 200,
  "notification_db": 200,
  "webhooks": 4,
  "version": "v1",
  "uptime": 3612
}
```

Each API field reports the actual HTTP status code obtained from a lightweight probe (e.g. a `HEAD` request). Unreachable services report their last known code or `503`.

### Auth *(Advanced Task)*

`POST /envdash/v1/auth/` is always public. All other routes require an `X-API-Key` header. Missing keys return `401 Unauthorized`; invalid or revoked keys return `403 Forbidden`.

| Method | Path | Description | Status Codes |
|--------|------|-------------|--------------|
| `POST` | `/envdash/v1/auth/` | Register a new client and receive an API key | 201 Created / 400 Bad Request |
| `DELETE` | `/envdash/v1/auth/{key}` | Revoke an API key | 204 No Content / 404 Not Found |

---

## Caching Strategy

Upstream API responses are cached in **Firestore** to minimise repeated outbound calls and avoid rate-limit exhaustion.

- **Storage**: All cache entries are stored as Firestore documents, so they persist across service restarts.
- **TTL**: Each upstream data type has its own cache TTL chosen to balance freshness against unnecessary API calls:
  - Country metadata: **24 hours** (changes rarely)
  - Weather forecasts: **1 hour** (forecasts update hourly)
  - Air quality readings: **30 minutes** (AQ readings update sub-hourly)
  - Currency rates: **2 hours** (exchange rates are stable intra-day)

  On read, the entry timestamp is compared to the current time. Stale entries trigger a fresh fetch and cache overwrite. Firestore does not evict entries automatically — eviction is handled client-side at read time.
- **Cache keys** are derived from the upstream endpoint and normalised request parameters (e.g. latitude/longitude rounded to two decimal places, ISO country code).
- **Within a single dashboard request**, fetched data is reused in-memory so that, for example, country metadata looked up for threshold evaluation is not fetched a second time for currency conversion.
- **Cache misses** do not fail the request. The service falls back to a direct upstream call and writes the result to cache before returning.
- **Nominatim** geocoding results are cached with a long TTL since geographic coordinates rarely change.
- **Currency rates** and **weather forecasts** are cached for the full `CACHE_MAX_AGE_HOURS` duration since intraday precision is not required for this service.

---

## Technical Decisions

- **Go standard library HTTP**: We use `net/http` with `http.Client` instances that carry explicit timeouts rather than a third-party HTTP framework. This keeps the dependency surface small and makes the code straightforward for course staff to read.
- **Go standard library routing**: Path parameters are handled using Go 1.22's built-in `net/http` ServeMux which natively supports `{id}` path parameters. No third-party router is used.
- **Repository interfaces**: All Firestore access goes through interface types. Handlers depend on the interfaces, not the concrete Firestore structs, making unit testing with in-memory fakes straightforward.
- **Thin handlers**: Handlers parse and validate the request, call a service or repository method, and write the response. Business logic lives in the service layer.
- **API efficiency**: Each dashboard retrieval fetches each upstream resource at most once. Data is passed between service functions in-memory rather than re-fetched. API filtering parameters are used where available to avoid retrieving unnecessary fields.
- **Partial failure**: If one upstream API (e.g. OpenAQ) fails during a dashboard fetch, the service logs the error and returns the dashboard with that field omitted or set to a zero value rather than returning a 500 to the client.
- **AQI calculation**: EPA breakpoint logic is applied to the mean PM2.5 and PM10 readings from nearby monitoring stations returned by OpenAQ.
- **Webhook dispatch**: `INVOKE` events are fired on every `GET /dashboards/{id}` call. `THRESHOLD` events are fired only when a monitored metric crosses its configured threshold. Dispatch is done with a short HTTP timeout so a slow webhook does not block the dashboard response.
- **Consistent error format**: All 4xx and 5xx responses return a JSON body `{ "error": "..." }` rather than plain text.

---

## Assumptions

- Country lookup is performed using the ISO 3166-1 alpha-2 code (`isoCode`) supplied at registration time. The `country` name field is treated as a human-readable label only and is not used for API lookups.
- Coordinates returned in the dashboard response are the country-level coordinates provided by REST Countries, not a precise geocoded point from Nominatim.
- Air quality readings are aggregated from the nearest available monitoring stations returned by OpenAQ for the country's coordinates. If no stations are found within a reasonable radius, the `airQuality` field is omitted from the response.
- Mean temperature and precipitation are calculated over the next 7 days of forecast data from Open-Meteo.
- Currency conversion rates are relative to NOK as the implied base, adjusted via the Currency API's base currency. Minor rounding differences from a direct pair lookup are expected.
- Webhook delivery is fire-and-forget. Failed dispatches are logged but not retried or queued.
- The `lastChange` timestamp format follows `YYYYMMDD HH:MM` as shown in the assignment specification examples.
- The `uptime` field in the status response is measured in seconds from the time the server process started.

---

## Known Issues & Edge Cases

- **OpenAQ search radius**: The assignment specification requires querying OpenAQ within 50 km of country coordinates. However, OpenAQ v3 enforces a hard maximum radius of 25 km. The service uses the maximum allowed radius of 25 km.
- **Norway air quality**: Norway has no active PM2.5 or PM10 monitoring stations in the OpenAQ v3 database within 25 km of Oslo. The service correctly returns `pm25: -1`, `pm10: -1`, `level: "unknown"` as sentinel values per the specification. Air quality works correctly for countries with active PM stations — confirmed working with Germany (Berlin).
- Nominatim enforces a strict one-request-per-second rate limit. Under concurrent load the geocoding step may be slow. A simple in-process debounce is applied but is not a substitute for a proper queue.
- Currency API free-tier keys return rates relative to a fixed base currency. The conversion logic compensates for this but may introduce minor rounding differences compared to a direct pair lookup.
- Firestore does not support server-side TTL expiry on arbitrary fields. Cache eviction is handled client-side at read time; stale entries accumulate in Firestore until overwritten by a fresh fetch.
- If `FIREBASE_CREDENTIALS_FILE` is not set and ADC are not configured, the server will fail to start with a clear error message rather than failing silently on the first request.
- Webhook endpoints that return non-2xx responses are logged but do not cause a retry. Failed dispatches are not queued for later delivery.

---

## Testing

Tests are located in the `tests/` directory and use the standard `net/http/httptest` package.

```bash
# Run all tests
go test ./...

# Run with coverage report
go test -cover ./...

# Run a specific package
go test -v ./tests/handlers/
```

### Test approach

- **Table-driven tests** are used for all endpoint groups. Each table entry defines an HTTP method, path, request body, expected status code, and (where applicable) a partial expected response body.
- **Upstream API stubs** replace all external HTTP clients during handler tests. Stubs live in `tests/stubs/` and return hard-coded fixtures so tests never call live APIs.
- **Firestore**: Integration tests use a real Firestore instance — Firebase is not mocked. Handler-level tests use in-memory fakes from `tests/fakes/` that satisfy the store interfaces.
- **Coverage**: Aim for maximum coverage as measured by `go test -cover`. All endpoint handlers have at least one table-driven test case.
- **Auth middleware** is tested to confirm that protected routes return `401` for missing keys and `403` for invalid/revoked keys, and that `/envdash/v1/status/` and `POST /envdash/v1/auth/` remain publicly accessible.

---

## AI Declaration

AI assistance (Claude by Anthropic) was used in this project for the following purposes:

- Structuring and formatting the `README.md` file
- Assistance with code commenting and documentation across project files
- Formulating and wording commit messages for better commit history
- General guidance and help throughout the development process

All technical content, implementation decisions, and code in this project were produced by each group member.
