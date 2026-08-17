# SupportIQ

AI-powered customer support ticket intelligence platform. Go REST API backend
that accepts support tickets, stores them in MongoDB, and (progressively)
enriches them with AI-generated classification, priority, sentiment, summary,
and suggested responses.

## Status

Early scaffold. Building incrementally:

1. ~~Basic HTTP server~~
2. ~~Ticket REST API (in-memory)~~
3. ~~MongoDB-backed ticket storage~~
4. Authentication (JWT, roles: admin/agent/user)
5. AI analysis service integration
6. Background workers for async AI processing
7. Analytics APIs, caching, observability, tests, Docker

## Running locally

Requires Go 1.26+ and a local MongoDB instance.

```bash
cp .env.example .env
go run ./cmd/server
```

Health check: `GET http://localhost:8080/health`
