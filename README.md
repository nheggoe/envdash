# Air Quality and Environment Dashboard Service

Backend service for configurable dashboards that aggregate environmental and geographical data for selected countries.
Developed for PROG2005 – Cloud Technologies at NTNU (Spring 2026).

Clients register dashboard configurations per country and retrieve dynamically generated dashboards. The service
integrates weather, air quality, country, and currency data from multiple upstream APIs and uses Firebase Firestore for
persistence. The architecture follows a layered design with clear separation between HTTP handling, business logic, and
data access.

**Live service:** http://10.212.173.2:8080/envdash/v1/spec

## Prerequisites

- Go 1.26.1 (or Docker)
- [mise](https://mise.jdx.dev/) (optional)
- `.env` file in project root — see [Configuration](#configuration)
- Firebase service account file (`service-account.json`) in project root

## Running

### With mise

```bash
mise run prod
```

### Locally

```bash
go run ./cmd/server
```

### Docker

```bash
docker compose up -d
```

The service will be available at `http://localhost:8080/envdash/v1`.

## Configuration

The service is configured via environment variables. Both `.env` and direct environment variables are supported. An
example is provided in [`.env.example`](.env.example). Variables marked with `*` are required.

### Server Config

| Name           | Default | Description                                                                                              |
|----------------|---------|----------------------------------------------------------------------------------------------------------|
| `PORT`         | `8080`  | The port number the server will be listening on.                                                         |
| `LOG_LEVEL`    | `INFO`  | Configure the logger level, supports `DEBUG`, `INFO`, `WARN`, `ERROR`. (from most verbose to most quiet) |          
| `PRETTY_PRINT` | `false` | Configure if the server should response with formatted JSON string.                                      |

### Router Config

| Name       | Default             | Description                                                                                                               |
|------------|---------------------|---------------------------------------------------------------------------------------------------------------------------|
| `PREFIX`   | `/envdash/v1`       | The path prefix for all endpoints (e.g., `/envdash/v1/status`). Set to empty string to serve from root (e.g., `/status`). |
| `BASE_URL` | `localhost:${PORT}` | Allows the API reference UI to point to the correct spec file when using a domain name URL. (e.g. `https://example.com`)  |

### Client Config

| Name                 | Default                               | Description                                       |
|----------------------|---------------------------------------|---------------------------------------------------|
| `COUNTRIES_API_URL`  | `http://129.241.150.113:8080`         | RESTCountries API URL.                            | 
| `CURRENCY_API_URL`   | `http://129.241.150.113:9090`         | Currency API URL.                                 |
| `NOMINATIM_API_URL`  | `https://nominatim.openstreetmap.org` | Nominatim API URL.                                |
| `OPENAQ_API_URL`     | `https://api.openaq.org`              | OpenAQ API URL.                                   |
| `OPENAQ_API_KEY`*    |                                       | API key is required to fetch from the OpenAQ API. |
| `OPEN_METEO_API_URL` | `https://api.open-meteo.com`          | Open Meteo API URL.                               |

> **Note:** API URLs must be base URLs without path segments. The client code appends versioned paths internally
> (e.g., `/v3.1/`, `/currency/`). Including them in the URL causes double paths and upstream errors.

### DB Config

| Name                             | Default                     | Description                                          |
|----------------------------------|-----------------------------|------------------------------------------------------|
| `FIREBASE_PROJECT_ID`*           |                             | Firebase Project ID                                  |
| `GOOGLE_APPLICATION_CREDENTIALS` | `service-account-file.json` | Path to Firebase Admin SDK service account JSON file |

### Jobs

| Name                   | Default | Description                                    |
|------------------------|---------|------------------------------------------------|
| `CACHE_PURGE_INTERVAL` | `8h`    | Interval for the background stale-cache purger |

---

## API Endpoints

All endpoints are prefixed with the `PREFIX` variable (default `/envdash/v1`). For the full interactive OpenAPI 3.1
specification, visit `/spec`.

### Status

| Method | Path      | Description          |
|--------|-----------|----------------------|
| `GET`  | `/status` | Service health check |

### Registrations

| Method   | Path                              | Description                     |
|----------|-----------------------------------|---------------------------------|
| `POST`   | `/registrations`                  | Create a registration           |
| `GET`    | `/registrations`                  | Retrieve all registrations      |
| `HEAD`   | `/registrations`                  | Check availability              |
| `DELETE` | `/registrations`                  | Delete multiple registrations   |
| `GET`    | `/registrations/{registrationId}` | Retrieve a registration         |
| `PUT`    | `/registrations/{registrationId}` | Replace a registration          |
| `PATCH`  | `/registrations/{registrationId}` | Partially update a registration |
| `DELETE` | `/registrations/{registrationId}` | Delete a registration           |

### Dashboards

| Method | Path                           | Description                                       |
|--------|--------------------------------|---------------------------------------------------|
| `GET`  | `/dashboards/{registrationId}` | Retrieve a populated dashboard for a registration |

### Notifications

| Method   | Path                              | Description                   |
|----------|-----------------------------------|-------------------------------|
| `GET`    | `/notifications`                  | Retrieve all notifications    |
| `POST`   | `/notifications`                  | Create a notification         |
| `DELETE` | `/notifications`                  | Delete multiple notifications |
| `GET`    | `/notifications/{notificationId}` | Retrieve a notification       |
| `DELETE` | `/notifications/{notificationId}` | Delete a notification         |

### Authentication

| Method   | Path             | Description    |
|----------|------------------|----------------|
| `POST`   | `/auth`          | Create API key |
| `DELETE` | `/auth/{apiKey}` | Revoke API key |

## Testing

```bash
go test ./...             # unit tests
mise run test             # unit tests via mise — load required envs
mise run test:integration # integration tests
```

## Project Structure

```
cmd/server/main.go          entrypoint
internal/
  config/                    environment-based configuration
  server/                    http.Server wrapper with graceful shutdown
  router/                    ServeMux route registration
  middleware/                auth, logging, recovery, request ID, URL cleanup
  handler/                   HTTP handlers (one sub-mux per resource)
  response/                  shared JSON response and error helpers
  service/                   business logic and orchestration
  repo/                      repository interfaces
  firestore/                 Firestore implementations of repo interfaces
  client/                    HTTP clients for upstream APIs + cache-aside decorator
  model/                     domain types
  job/                       background jobs (PurgeCache)
  util/                      generic FP helpers (Compose, Reduce, Map, Filter)
```

## Architecture

The system follows a layered architecture where each layer only depends on the layer directly below it.

```mermaid
flowchart LR
    A[HTTP Request] --> B[Middleware]
    B --> C[Handler]
    C --> D[Service]
    D --> E[Repo Interface]
    D --> F[Client - cached]
    E --> G[(Firestore)]
    F --> H[Upstream API]
```

* **Handler** — one sub-`ServeMux` per resource, delegates to the service layer and encodes responses via shared
  `response` helpers.
* **Service** — business rules, validation, and orchestration. Independent upstream calls are fanned out concurrently
  via `errgroup`.
* **Repo / Firestore** — thin interfaces in `repo/`, implemented by `firestore/`. Decoupled so the backing store can
  be swapped or stubbed in tests.
* **Client** — raw HTTP clients wrapped by a cache-aside decorator with `singleflight` deduplication. Per-client
  headers and rate limiting are injected at the `http.RoundTripper` level.
* **Middleware** — composed functionally via `middleware.Chain` and applied once in `main.go`.

## Caching

The service uses Firebase Firestore as a distributed cache for upstream API responses to minimize outbound requests and
respect external rate limits. Each entry is stored with an expiration timestamp. On retrieval, expired entries are
treated as cache misses and deleted lazily. Concurrent requests for the same cache key are coalesced via [
`singleflight`](https://pkg.go.dev/golang.org/x/sync/singleflight)
so only one upstream call is made.

### TTL choices

| Data source                   | TTL        | Rationale                                                                                                                                                           |
|-------------------------------|------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Country info (REST Countries) | 24 hours   | Country metadata (borders, capitals, currencies) changes infrequently; a daily refresh is more than sufficient.                                                     |
| Geocoding (Nominatim)         | 24 hours   | Capital city coordinates are stable; caching avoids repeated geocoding requests and respects Nominatim's 1 req/sec limit.                                           |
| Weather forecast (Open-Meteo) | 15 minutes | Weather conditions evolve over the course of hours; 15 minutes balances freshness against the high request volume dashboards can generate.                          |
| Air quality (OpenAQ)          | 10 minutes | Sensor readings update near-real-time; the shortest TTL keeps data current while still absorbing bursts of repeated requests.                                       |
| Currency exchange rates       | 1 hour     | Exchange rates shift throughout a trading day but not minute-to-minute for most consumer use cases; an hourly window avoids stale data without excessive API calls. |

### Background purge

A background job (`CACHE_PURGE_INTERVAL`, default `8h`) periodically queries Firestore for documents whose
`expires_at` is in the past and bulk-deletes them. This prevents unbounded growth of expired entries between lazy
evictions.

---

## API Efficiency

The service is designed to minimize the number of outbound requests to external APIs.

Key strategies include:

* Upstream API responses are cached in Firestore to avoid repeated calls for the same data
* Dashboard retrieval only queries APIs required by the enabled feature flags
* Independent API calls (weather, air quality, currency) are executed concurrently
* Shared data (e.g., country coordinates) is reused across API calls when possible

This approach reduces latency and avoids unnecessary loads on third-party services, which are explicitly assessed in the
assignment.

## Advanced Features

The following advanced features have been implemented:

* API key authentication with persistent storage in Firebase
* PATCH support for partial updates in registrations and notifications
* HEAD support on selected endpoints for lightweight availability checks
* Extended threshold operators: `>=` and `<=` in addition to the required `>` and `<`
* Firestore-backed caching with TTL and automatic cache purging
* Concurrent upstream API requests using [`errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup)
* Startup health check that probes all upstream APIs and logs warnings for misconfigurations
* Interactive API reference (Scalar) served at `/spec`

## Third-Party Dependencies

The project is built primarily with Go's standard library and the Firebase/Firestore SDK as expected by the assignment.
The following additional libraries are included, each chosen for a specific reason:

| Dependency                                                                          | Purpose                               | Justification                                                                                                                                                                                                                               |
|-------------------------------------------------------------------------------------|---------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [`cloud.google.com/go/firestore`](https://pkg.go.dev/cloud.google.com/go/firestore) | Firestore client SDK                  | Required by the assignment for persistence. Pulls in `google.golang.org/api` and `google.golang.org/grpc` transitively.                                                                                                                     |
| [`github.com/joho/godotenv`](https://github.com/joho/godotenv)                      | Load `.env` files                     | Provides a single-call way to populate `os.Getenv` from a `.env` file at startup, avoiding manual parsing. Widely adopted and has zero transitive dependencies.                                                                             |
| [`golang.org/x/sync`](https://pkg.go.dev/golang.org/x/sync)                         | `errgroup` and `singleflight`         | `errgroup` runs independent upstream API calls concurrently with unified error propagation. `singleflight` deduplicates concurrent cache misses for the same key. Both are maintained by the Go team as extended standard library packages. |
| [`golang.org/x/time`](https://pkg.go.dev/golang.org/x/time/rate)                    | Token-bucket rate limiter             | Enforces Nominatim's mandatory 1 request/second policy at the HTTP transport level. The standard library has no built-in rate limiter; `x/time/rate` is the canonical Go-team solution.                                                     |
| [`github.com/stretchr/testify`](https://github.com/stretchr/testify)                | Test assertions (`assert`, `require`) | Test-only dependency that reduces boilerplate in table-driven tests. Does not ship in the production binary.                                                                                                                                |

> The `golang.org/x/*` modules are maintained by the Go project and follow the same compatibility guarantees as the
> standard library. They are not "third-party" in the traditional sense but are listed here for completeness.

## Design Decision

- **Trailing-slash normalization:** An `AppendSlash` middleware appends a trailing slash to all requests that lack one,
  avoiding code duplication and redirects.
- **Unauthorized takes precedence over not-found:** on non-public endpoints. `/status/not-found` returns `404`, but
  `/registrations/not-found` returns `401` when no API key is present — this prevents unauthenticated users from
  listing valid resource IDs.
- **Air quality searches near the capital, not the country centroid.** The service geocodes the capital city via
  Nominatim and queries OpenAQ for monitoring stations within 25 km (the API maximum). Country centroids are often
  far from populated areas (e.g., Norway's centroid is in the mountains), so searching near the capital yields
  meaningful data. If the capital cannot be geocoded, the service falls back to the centroid.
- **Notifications are not tied to specific configuration IDs.** They apply across all registrations. A notification
  is only dispatched when the ISO code and event type match. Threshold events are not actively monitored — they are
  evaluated on dashboard retrieval against the populated feature values.

## Known Issues

* The system depends on external APIs, which may affect availability and response time.
* Firebase configuration must be correctly provided for the application to start.
* The assignment specification requests air quality data within 50 km of the country, but the
  [OpenAQ v3 `/locations` endpoint](https://docs.openaq.org/api/operations/locations_get_v3_locations_get) enforces a
  maximum radius of 25,000 m (25 km). The service uses the API maximum.
* Registrations accept a country name (not only an ISO code), which is resolved via the REST Countries
  `/name/{name}` endpoint. That API performs a substring match, so ambiguous names can return unexpected results — for
  example, `"china"` matches *Taiwan* (officially "Republic of China") before the People's Republic of China. This is a
  known upstream behavior and cannot be fully mitigated without restricting input to ISO alpha codes.

---

## Group Organization and Decisions

The project was developed by a group of three members working collaboratively without a designated leader. Decisions
were made jointly during weekly meetings, where progress, task distribution, and design choices were discussed.

Work was organized through agreed deadlines, and responsibilities were distributed based on group discussions. The group
followed consistent coding practices based on prior coursework and adopted a layered architecture to maintain clear
separation of concerns.

## Group Contributions

| Name     | Contributions                                                                                                                                                              |
|----------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Nick     | Service layer implementation, unit testing, integration testing, E2E testing, Deployment                                                                                   |
| Kristine | Firebase/Firestore setup and implementation, including database creation, persistence layer, transactional operations, and Firestore integration testing.                  |
| Mihailo  | Implemented external API clients, contributed to service layer logic, developed the dashboard endpoint, and performed refactoring to improve structure and maintainability |

---

## Deployment

The service is containerized via Docker and configured entirely through environment variables —
see [Configuration](#configuration). A `compose.yaml` is included for easy deployment.

It is currently deployed on NTNU SkyHigh (OpenStack) and reachable on NTNU's local network
at http://10.212.173.2:8080/envdash/v1/spec.

## External APIs

| Service            | Endpoint / Documentation                                                                                                                                  | Notes                                                           |
|--------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------|
| REST Countries API | API: [http://129.241.150.113:8080/v3.1](http://129.241.150.113:8080/v3.1)<br>Docs: [http://129.241.150.113:8080](http://129.241.150.113:8080)             | Course-hosted instance                                          |
| Open-Meteo         | Docs: https://open-meteo.com/en/features                                                                                                                  | Externally hosted — use responsibly                             |
| OpenAQ v3          | API: https://api.openaq.org/v3<br>Docs: https://docs.openaq.org/                                                                                          | Free key via explore.openaq.org. Raw µg/m³                      |
| Nominatim (OSM)    | Docs: https://nominatim.org/release-docs/develop/api/Overview/                                                                                            | No key required. Must set `User-Agent` header. 1 req/sec limit. |
| Currency API       | API: [http://129.241.150.113:9090/currency/](http://129.241.150.113:9090/currency/)<br>Docs: [http://129.241.150.113:9090/](http://129.241.150.113:9090/) | Course-hosted instance                                          |
