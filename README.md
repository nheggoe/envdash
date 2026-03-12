# Air Quality & Environment Dashboard Service

Backend service for the **PROG2005 - Cloud Technologies** group assignment.

The project will provide configurable dashboards with environmental data for countries by aggregating data from multiple external APIs.

## Tech Stack

* Go (Golang)
* Firebase Firestore
* Docker
* OpenStack (SkyHigh)

## Running the Server

```bash
go run cmd/server/main.go
```

The server runs on:

```
http://localhost:8080
```

## Current Endpoint

```
GET /envdash/v1/status/
```

Example response:

```json
{
  "status": "ok"
}
```

## Project Structure

```
cmd/server             - application entry point
internal/handlers      - HTTP handlers
internal/models        - data models
internal/services      - business logic
internal/repository    - database access
internal/external      - external API clients
internal/cache         - caching
internal/notifications - webhook system
tests                  - tests
docs                   - documentation
```

