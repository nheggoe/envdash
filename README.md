# Air Quality and Environment Dashboard Service

**Live service:** http://10.212.173.2:8080/envdash/v1

This project is developed as part of the course PROG2005 - Cloud Technologies at NTNU (Spring 2026).

The system provides a backend service for configurable dashboards that aggregate environmental and geographical data for
selected countries. Data is retrieved from multiple external APIs, processed, and exposed through a RESTful interface.

---

## Overview

The application allows clients to register dashboard configurations for countries and retrieve dynamically generated
dashboards based on those configurations. The system integrates external services for weather, air quality, country
information, and currency data, and uses Firebase Firestore for persistence.

The architecture follows a layered design with separation between HTTP handling, business logic, and data access.

---

## Technologies

* Go (Golang)
* Firebase Firestore
* Docker
* External REST APIs

---

## Running the Application

### Requirements

The following files must be present in the project root:

* `.env` file containing environment variables
* Firebase service account file (`service-account.json`)

---

### Local execution

```bash
go run cmd/server/main.go
```

The service will be available at:

```
http://localhost:8080/envdash/v1
```

---

### Docker

Build and run with Docker:

```bash
docker build -t envdash:latest .
docker run \
  --rm \
  --env-file .env \
  -v $(pwd)/service-account.json:/app/service-account.json \
  -p 8080:8080 \
  envdash:latest

# <hostport>:<configured-port> (default 8080)
```

The service will be available at:

```
http://localhost:8080/envdash/v1
```

---

## Configuration

### Environment Variables

Our application supports both `.env` as well as read from the environment directly.

An example of `.env` is provided in `.env.example`.

All variables postfixed with `*` means it is required.

#### Server Config

| Name           | Default | Description                                                                                              |
|----------------|---------|----------------------------------------------------------------------------------------------------------|
| `PORT`         | `8080`  | The port number the server will be listening on.                                                         |
| `LOG_LEVEL`    | `INFO`  | Configure the logger level, supports `DEBUG`, `INFO`, `WARN`, `ERROR`. (from most verbose to most quiet) |          
| `PRETTY_PRINT` | `false` | Configure if the server should response with formatted JSON string.                                      |

#### Router Config

| Name       | Default             | Description                                                                                                               |
|------------|---------------------|---------------------------------------------------------------------------------------------------------------------------|
| `PREFIX`   | `/envdash/v1`       | The path prefix for all endpoints (e.g., `/envdash/v1/status`). Set to empty string to serve from root (e.g., `/status`). |
| `BASE_URL` | `localhost:${PORT}` | Allows the Swagger UI to points to the correct yaml file when using domain name url. (e.g. `https://example.com`)         |

#### Client Config

| Name                 | Default                               | Description                                       |
|----------------------|---------------------------------------|---------------------------------------------------|
| `COUNTRIES_API_URL`  | `http://129.241.150.113:8080`         | RESTCountries API URL.                            | 
| `CURRENCY_API_URL`   | `http://129.241.150.113:9090`         | Currency API URL.                                 |
| `NOMINATIM_API_URL`  | `https://nominatim.openstreetmap.org` | Nominatim API URL.                                |
| `OPENAQ_API_URL`     | `https://api.openaq.org`              | OpenAQ API URL.                                   |
| `OPENAQ_API_KEY`*    |                                       | API key is required to fetch from the OpenAQ API. |
| `OPEN_METEO_API_URL` | `https://api.open-meteo.com`          | Open Meteo API URL.                               |

#### DB Config

| Name                             | Default                     | Description                                                                    |
|----------------------------------|-----------------------------|--------------------------------------------------------------------------------|
| `FIREBASE_PROJECT_ID`*           |                             | Firebase Project ID                                                            |
| `GOOGLE_APPLICATION_CREDENTIALS` | `service-account-file.json` | Firebase -> Project settings -> Firebase Admin SDK -> Generate new private key |

#### Jobs

| Name                   | Default | Description                                 |
|------------------------|---------|---------------------------------------------|
| `CACHE_PURGE_INTERVAL` | `8h`    | Timer interval for removing the stale cache |

---

## API Endpoints

Here is an overview of all available endpoints, all endpoints are prefixed with the `PREFIX` environmental variable.

For detailed API specification, visit the `/spec` endpoint, which serves an interactive OpenAPI 3.1 specification with
Swagger UI.

### Status Endpoints

#### `/status`

| Method | Description          |
|--------|----------------------|
| `GET`  | Service health check |

---

### Registrations Endpoints

#### `/registrations`

| Method   | Description                   |
|----------|-------------------------------|
| `POST`   | Create a registration         |
| `GET`    | Retrieve all registrations    |
| `HEAD`   | Check availability            |
| `DELETE` | Delete multiple registrations |

#### `/registrations/{id}`

| Method   | Description                     |
|----------|---------------------------------|
| `GET`    | Retrieve a registration         |
| `PUT`    | Replace a registration          |
| `PATCH`  | Partially update a registration |
| `DELETE` | Delete a registration           |

---

### Dashboards Endpoints

#### `/dashboards/{id}`

| Method | Description                                                   |
|--------|---------------------------------------------------------------|
| `GET`  | Retrieve a populated dashboard for the given configuration ID |

---

### Notifications Endpoints

#### `/notifications`

| Method   | Description                   |
|----------|-------------------------------|
| `GET`    | Retrieve all notifications    |
| `POST`   | Create a notification         |
| `DELETE` | Delete multiple notifications |

#### `/notifications/{id}`

| Method   | Description           |
|----------|-----------------------|
| `GET`    | Retrieve notification |
| `DELETE` | Delete notification   |

---

### Authentication Endpoints

#### `/auth`

| Method | Description    |
|--------|----------------|
| `POST` | Create API key |

#### `/auth/{apiKey}`

| Method   | Description    |
|----------|----------------|
| `DELETE` | Revoke API key |

---

## Project Structure

```
cmd/server              Application entry point

internal/handler        HTTP handlers  
internal/service        Business logic  
internal/repo           Data access layer  
internal/firestore      Firestore integration  
internal/client         External API clients  
internal/model          Domain models  
internal/router         Route configuration  
internal/middleware     Middleware  
internal/config         Configuration handling  
internal/util           Utilities  
internal/cache          Caching  
internal/notifications  Notification system  

tests                   Test files  
docs                    Documentation  
```

---

## Testing

The application includes both unit tests and integration tests.

Run all unit tests:

```bash
go test ./...
```

or

```bash
mise run test
```

Run all integration tests

```bash
mise run test:integration
```

---

## Architecture

The system follows a layered architecture:

* Handler layer: HTTP request handling and response formatting
* Service layer: business logic and orchestration
* Repository layer: persistence and data access
* Client layer: communication with external APIs

---

## Caching

The service uses Firebase Firestore as a distributed cache for responses for upstream APIs to minimize unnecessary
outbound requests and respect external rate limits.

Cached responses include:

* Country data from the REST Countries API
* Weather forecasts from Open-Meteo
* Air quality readings from OpenAQ
* Currency exchange rates

Each cache entry is stored with an expiration timestamp (TTL). On retrieval, expired entries are treated as cache misses
and removed automatically.

In addition to time-based expiration on access, a background cache purging job runs at a configurable interval to ensure
that stale cache entries are cleaned up proactively.

This strategy ensures:

* Reduced API load
* Improved response times
* Compliance with assignment requirements for efficient API usage

---

## API Efficiency

The service is designed to minimize the number of outbound requests to external APIs.

Key strategies include:

* Upstream API responses are cached in Firestore to avoid repeated calls for the same data
* Dashboard retrieval only queries APIs required by the enabled feature flags
* Independent API calls (weather, air quality, currency) are executed concurrently
* Shared data (e.g. country coordinates) is reused across API calls when possible

This approach reduces latency and avoids unnecessary load on third-party services, which is explicitly assessed in the
assignment.

## Advanced Features

The following advanced features have been implemented:

* API key authentication with persistent storage in Firebase
* PATCH support for partial updates in registrations and notifications
* HEAD support on selected endpoints for lightweight availability checks
* Firestore-backed caching with TTL and automatic cache purging
* Concurrent upstream API requests using errgroup
* Interactive Swagger UI served at `/spec`

## Webhook Edge Cases

If a webhook is registered for a feature that is disabled in the corresponding dashboard configuration, the registration
is accepted but the webhook will never trigger.

This applies in particular to threshold-based webhooks if the monitored field is not enabled.

## Design Decision

* To be able to handle request with or without trailing-slash, we have implemented the `CleanURL` middleware to
  normalize all requests.
  This middleware prepends a tailing slash on all requests without it, to avoid code duplication or necessary redirects.

* The unauthorized response will take precedence over the not found response on none public endpoints. For example, a
  request to `/status/not-found` will result in 404 not found, but a request to `/registrations/not-found` will result
  in 401 unauthorized when there is no-api-key present. This will prevent unauthenticated
  users from listing valid resource IDs.

---

## Known Issues

* The system depends on external APIs, which may affect availability and response time.
* Firebase configuration must be correctly provided for the application to start.

---

## Group Organization and Decisions

The project was developed by a group of three members working collaboratively without a designated leader. Decisions
were made jointly during weekly meetings, where progress, task distribution, and design choices were discussed.

Work was organized through agreed deadlines, and responsibilities were distributed based on group discussions. The group
followed consistent coding practices based on prior coursework, and adopted a layered architecture to maintain clear
separation of concerns.

---

## Group Contributions

| Name     | Contributions                                                                                                                                                              |
|----------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Nick     | Service layer implementation, unit testing, integration testing, E2E testing, Deployment                                                                                   |
| Kristine | Firebase/Firestore setup and implementation, including database creation, persistence layer, transactional operations, and Firestore integration testing.                  |
| Mihailo  | Implemented external API clients, contributed to service layer logic, developed the dashboard endpoint, and performed refactoring to improve structure and maintainability |

---

## Deployment

The service is deployed on SkyHigh (OpenStack) and is currently running at:

http://10.212.173.2:8080/envdash/v1

The application is containerized using Docker and configured entirely through environment variables. Each group member
may deploy their own instance on one of hte available SkyHigh virtual machines. 
