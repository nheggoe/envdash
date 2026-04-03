# Air Quality and Environment Dashboard Service

This project is developed as part of the course PROG2005 - Cloud Technologies at NTNU (Spring 2026).

The system provides a backend service for configurable dashboards that aggregate environmental and geographical data for selected countries. Data is retrieved from multiple external APIs, processed, and exposed through a RESTful interface.

---

## Overview

The application allows clients to register dashboard configurations for countries and retrieve dynamically generated dashboards based on those configurations. The system integrates external services for weather, air quality, country information, and currency data, and uses Firebase Firestore for persistence.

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

Build the image:

```bash
docker build -t envdash .
```

Run the container:

```bash
docker run --env-file .env \
  -v $(pwd)/service-account.json:/app/service-account.json \
  -p 8080:8080 \
  envdash
```

The service will be available at:

```
http://localhost:8080/envdash/v1
```

---

## Configuration

Configuration is handled through environment variables. An example is provided in `.env.example`.

Key variables include:

* `PORT`
* `PREFIX`
* `COUNTRIES_API_URL`
* `CURRENCY_API_URL`
* `OPENAQ_API_URL`
* `OPEN_METEO_API_URL`
* `FIREBASE_PROJECT_ID`
* `GOOGLE_APPLICATION_CREDENTIALS`

Firebase requires the following configuration:

```
FIREBASE_PROJECT_ID=<project-id>
GOOGLE_APPLICATION_CREDENTIALS=/app/service-account.json
```

---

## API Endpoints

All endpoints are prefixed with `/envdash/v1`.

### Status

| Method | Endpoint | Description          |
| ------ | -------- | -------------------- |
| GET    | /status/ | Service health check |

---

### Registrations

| Method | Endpoint        | Description                   |
| ------ | --------------- | ----------------------------- |
| POST   | /registrations/ | Create a registration         |
| GET    | /registrations/ | Retrieve all registrations    |
| HEAD   | /registrations/ | Check availability            |
| DELETE | /registrations/ | Delete multiple registrations |

| Method | Endpoint             | Description                     |
| ------ | -------------------- | ------------------------------- |
| GET    | /registrations/{id}/ | Retrieve a registration         |
| PUT    | /registrations/{id}/ | Replace a registration          |
| PATCH  | /registrations/{id}/ | Partially update a registration |
| DELETE | /registrations/{id}/ | Delete a registration           |

---

### Dashboards

| Method | Endpoint          | Description                          |
| ------ | ----------------- | ------------------------------------ |
| GET    | /dashboards/{id}/ | Generate dashboard from registration |

---

### Notifications

| Method | Endpoint        | Description                   |
| ------ | --------------- | ----------------------------- |
| GET    | /notifications/ | Retrieve all notifications    |
| POST   | /notifications/ | Create notification           |
| DELETE | /notifications/ | Delete multiple notifications |

| Method | Endpoint             | Description           |
| ------ | -------------------- | --------------------- |
| GET    | /notifications/{id}/ | Retrieve notification |
| DELETE | /notifications/{id}/ | Delete notification   |

---

### Authentication

| Method | Endpoint        | Description    |
| ------ | --------------- | -------------- |
| POST   | /auth/          | Create API key |
| DELETE | /auth/{apiKey}/ | Revoke API key |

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

Run all tests:

```bash
go test ./...
```

---

## Architecture

The system follows a layered architecture:

* Handler layer: HTTP request handling and response formatting
* Service layer: business logic and orchestration
* Repository layer: persistence and data access
* Client layer: communication with external APIs

---

## Known Issues

* The system depends on external APIs, which may affect availability and response time.
* Firebase configuration must be correctly provided for the application to start.

---

## Group Organization and Decisions

The project was developed by a group of three members working collaboratively without a designated leader. Decisions were made jointly during weekly meetings, where progress, task distribution, and design choices were discussed.

Work was organized through agreed deadlines, and responsibilities were distributed based on group discussions. The group followed consistent coding practices based on prior coursework, and adopted a layered architecture to maintain clear separation of concerns.

---

## Group Contributions

| Name     | Contributions                                                                                                                                                              |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Nick     |                                                                                                                                                                            |
| Kristine |                                                                                                                                                                            |
| Mihailo  | Implemented external API clients, contributed to service layer logic, developed the dashboard endpoint, and performed refactoring to improve structure and maintainability |

---

## Deployment

The service will be deployed on SkyHigh (OpenStack). The deployment link will be added here.
