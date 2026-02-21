# Game Calendar

A REST API service for viewing and scheduling in-person miniature wargame events. Built with Go and the Gin web framework.

## Features

- View events by ID
- View all events for a specific user
- Create and manage wargame event scheduling

## API Endpoints

Base path: `/api/v1/events/`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/:eventId` | Get a specific event by ID |
| GET | `/user/:userId` | Get all events for a user |
| POST | `/:eventId` | Create/update an event |

### Event Schema

```json
{
  "id": 1,
  "title": "40K Tournament - Round 2",
  "description": "Bring a 2000pt list",
  "timeStamp": "2026-03-15T14:00:00Z",
  "users": [1, 2, 3],
  "isDeleted": false,
  "createdAt": "2026-02-01T10:00:00Z",
  "lastModifiedAt": "2026-02-10T12:00:00Z"
}
```

## Getting Started

### Prerequisites

- Go 1.25+
- Docker (optional)

### Run locally

```bash
go mod download
go run ./cmd/
```

The server starts on `:8080` by default (Gin default port).

### Run with Docker

```bash
docker build -t gamecalendar .
docker run -p 8080:8080 gamecalendar
```

## Project Structure

```
.
├── cmd/
│   └── main.go               # Entry point
├── internal/
│   ├── events/
│   │   ├── routes.go         # HTTP handlers and route registration
│   │   ├── services.go       # Business logic
│   │   └── types.go          # Event and response types
│   └── router/
│       └── router.go         # Gin engine setup
├── Dockerfile
└── go.mod
```

## Tech Stack

- **Language:** Go
- **Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Container:** Docker (scratch base image)
