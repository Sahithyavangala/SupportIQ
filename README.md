# SupportIQ

AI-powered customer support ticket intelligence platform. A Go REST API
backend that accepts support tickets, stores them in MongoDB, and
asynchronously enriches them with AI-generated classification, priority,
sentiment, and a summary via a background worker pool.

## Architecture

```
React/Angular frontend (not built yet)
            |
            | REST (JWT bearer auth)
            v
      Go backend (cmd/server)
   ┌─────────────────────────┐
   │ auth / users             │
   │ tickets                  │
   │ analytics                │
   │ middleware (auth, roles, │
   │   logging)                │
   └───────┬──────────┬────────┘
           │          │
           v          v
       MongoDB   background worker pool
                       │  (goroutines + channel)
                       v
                 AI service (FastAPI, mock)
                 POST /predict -> category,
                 priority, sentiment, summary
```

Ticket creation returns `201` immediately; the AI analysis (category,
priority, sentiment, summary, confidence) is applied a moment later by a
background worker, not inline in the request.

## Project layout

```
cmd/server/       entrypoint, wiring
internal/
  auth/           JWT issuing/parsing, bcrypt hashing, Role type
  users/          user accounts, register/login/me, role management
  tickets/        ticket domain, in-memory + MongoDB repositories, handlers
  ai/             HTTP client for the AI prediction service
  worker/         background worker pool that calls the AI client
  analytics/      MongoDB aggregation for ticket metrics
  middleware/     auth, role, and structured logging middleware
  database/       MongoDB connection lifecycle
  config/         environment-based configuration
pkg/response/     consistent JSON response envelope
ai-service/       mock FastAPI prediction service (Python)
```

Tickets and users are both built behind a `Repository` interface with
swappable implementations (`MemoryRepository` for tests, `MongoRepository`
for real storage) — the service and handler layers never depend on Mongo
directly.

## Running locally (without Docker)

Requires Go 1.26+, Python 3.10+, and a local MongoDB instance.

```bash
cp .env.example .env
# edit .env if needed

# terminal 1: AI service
cd ai-service
python -m venv .venv
./.venv/Scripts/pip install -r requirements.txt   # .venv/bin/pip on macOS/Linux
./.venv/Scripts/uvicorn main:app --port 9000       # .venv/bin/uvicorn on macOS/Linux

# terminal 2: Go API
go run ./cmd/server
```

Health check: `GET http://localhost:8080/health`

## Running with Docker

```bash
docker compose up --build
```

Starts MongoDB, the AI service, and the Go API together. **Note:** this
compose stack was written carefully but not yet run end-to-end on this
machine (Docker wasn't installed here) — please run it and report back if
anything doesn't come up cleanly.

## Environment variables

See [.env.example](.env.example). Notably `ADMIN_BOOTSTRAP_EMAIL`: whichever
email registers matching this value is granted the `admin` role, solving the
chicken-and-egg problem of needing an admin to create the first admin.

## Roles

- **user** — create tickets, view/manage only their own tickets
- **agent** — view all tickets, update status/priority/assignment
- **admin** — everything agents can do, plus delete tickets, promote user
  roles, and view analytics

Promote a user: `PATCH /api/v1/users/:id/role` (admin only) with
`{"role": "agent"}`.

## API reference

All routes except `/health`, `/api/v1/auth/register`, and
`/api/v1/auth/login` require `Authorization: Bearer <token>`.

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/health` | none | |
| POST | `/api/v1/auth/register` | none | |
| POST | `/api/v1/auth/login` | none | |
| GET | `/api/v1/auth/me` | any | |
| PATCH | `/api/v1/users/:id/role` | admin | |
| POST | `/api/v1/tickets` | any | `createdBy` is always the caller |
| GET | `/api/v1/tickets` | any | users see only their own; `?status=&priority=&page=&limit=` |
| GET | `/api/v1/tickets/:id` | any | users can only fetch their own |
| PATCH | `/api/v1/tickets/:id` | agent, admin | |
| DELETE | `/api/v1/tickets/:id` | admin | |
| GET | `/api/v1/analytics/summary` | admin | totals by status/priority/AI category |

## Testing

```bash
go test ./...
```

Covers the ticket service (in-memory repository), the user service
(register/login/role bootstrap), and the auth package (bcrypt, JWT
generate/parse/expiry/tamper).

## Status / what's next

Built so far: auth + roles, ticket CRUD, MongoDB persistence with indexes,
AI integration via a background worker pool, analytics, structured logging,
unit tests, Docker.

Deliberately not yet built (next steps once you've reviewed this):
Redis caching, rate limiting, a real ML/LLM model behind the AI service,
cloud deployment. **Note on deployment:** Vercel doesn't run persistent Go
servers, background goroutine workers, or host MongoDB — it's built for
serverless functions and frontends. This backend needs a target like
Render, Railway, Fly.io, or Cloud Run; Vercel could still host a React
frontend that talks to it later.
