# SupportIQ

AI-powered customer support ticket intelligence platform. A Go REST API
backend that accepts support tickets, stores them in MongoDB, and
asynchronously enriches them with AI-generated classification, priority,
sentiment, and a summary via a background worker pool.

## Architecture

```
React frontend (frontend/)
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
frontend/         React + TypeScript dashboard (see frontend/README.md)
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

## Frontend

A React + TypeScript + Tailwind dashboard lives in [frontend/](frontend/) —
login/register, ticket list with live status/priority filters, ticket detail
with the AI analysis card, admin analytics, and user role management, all
with toast notifications. See [frontend/README.md](frontend/README.md) for
setup and Vercel deployment instructions.

```bash
cd frontend
cp .env.example .env   # point VITE_API_URL at your Go API
npm install
npm run dev
```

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
| GET | `/api/v1/users` | admin | list all users |
| PATCH | `/api/v1/users/:id/role` | admin | |
| POST | `/api/v1/tickets` | any | `createdBy` is always the caller |
| GET | `/api/v1/tickets` | any | users see only their own; `?status=&priority=&page=&limit=` |
| GET | `/api/v1/tickets/:id` | any | users can only fetch their own |
| PATCH | `/api/v1/tickets/:id` | agent, admin | |
| DELETE | `/api/v1/tickets/:id` | admin | |
| GET | `/api/v1/analytics/summary` | admin | totals by status/priority/AI category |

## Deploying to Render

You'll need: a Render account (github.com sign-in, free, no card required
for the free web service tier) and a reachable MongoDB connection string
(e.g. from MongoDB Atlas).

**Free tier heads up:** Render's free web services spin down after 15
minutes idle, so the first request after a quiet period takes ~30-50s to
wake up. Fine for a portfolio/demo link, not for production traffic.

### Option A — Blueprint (recommended, one pass for both services)

1. Push this repo to GitHub (already done for `SupportIQ`).
2. In the Render dashboard: **New** → **Blueprint** → connect this repo.
   Render reads [render.yaml](render.yaml) and proposes two services:
   `supportiq-api` and `supportiq-ai`.
3. Before confirming, Render will prompt for the env vars marked
   `sync: false` — fill in:
   - `MONGO_URI` — your MongoDB connection string
   - `ADMIN_BOOTSTRAP_EMAIL` — the email that should become the first admin
   - `AI_SERVICE_URL` — leave a placeholder for now (e.g. `http://localhost:9000`), you'll fix it in step 5
   - `REDIS_URL` — optional, leave blank to run without caching, or paste a free Upstash URL
   - `JWT_SECRET` is auto-generated by Render (`generateValue: true`), you don't need to set it
4. Click **Apply**. Both services build and deploy.
5. Once `supportiq-ai` is live, copy its public URL from its Render page
   (looks like `https://supportiq-ai.onrender.com`). Go to
   `supportiq-api` → **Environment**, set `AI_SERVICE_URL` to that URL,
   save — this triggers a redeploy of the API with the correct AI service
   address.
6. Visit `https://supportiq-api.onrender.com/health` to confirm it's live.

### Option B — Manual (two separate web services)

For each of `Dockerfile` (root) and `ai-service/Dockerfile`: **New** →
**Web Service** → connect the repo → set the Dockerfile path and context
→ set env vars from `.env.example` (for the API) → deploy. Same
`AI_SERVICE_URL` chicken-and-egg as above: deploy the AI service first,
then point the API's `AI_SERVICE_URL` at its live URL.

### After deploying

Register the admin account by hitting your live API's
`/api/v1/auth/register` with the email you set as
`ADMIN_BOOTSTRAP_EMAIL` — that account gets the `admin` role automatically.

## Testing

```bash
go test ./...
```

Covers the ticket service (in-memory repository), the user service
(register/login/role bootstrap), the auth package (bcrypt, JWT
generate/parse/expiry/tamper), and the cache package (against an in-process
Redis via miniredis — hit/miss, invalidation, TTL, and the nil-client
no-op path all exercised for real, not just compiled).

## Performance

### Redis caching

`internal/cache` is an optional cache-aside layer — nil-safe throughout, so
the app runs identically with or without `REDIS_URL` set (if Redis is
configured but unreachable at startup, the app logs a warning and runs
uncached rather than failing to boot). Two things are cached:

- **Ticket GET** (`ticket:<id>`, 15s TTL) — invalidated on update, AI
  analysis landing, or delete
- **Analytics summary** (`analytics:summary`, 30s TTL) — the aggregation
  behind it scans every ticket, so this avoids re-scanning on every
  dashboard load

Verified locally against a real Redis instance (not just the miniredis
tests): created a ticket, confirmed `ticket:<id>` appeared in Redis with
the correct TTL, confirmed it was invalidated on delete, and confirmed
`analytics:summary` cached with exactly the configured 30s TTL.

### Gzip compression

All responses are gzip-compressed when the client sends
`Accept-Encoding: gzip`. Measured on a real ticket-list response: **3325
bytes → 584 bytes (82% smaller)**, verified by decompressing the response
and confirming it round-trips to identical JSON.

### MongoDB index tuning

`tickets.List()` filters by status/priority and sorts by `createdAt` — that
needs a compound index covering all three fields together, not separate
single-field indexes, or MongoDB has to narrow with one index and then
sort the results in memory. Measured this directly: seeded 200,000
tickets locally, ran the exact query `List()` uses via `explain()`, before
and after adding the compound index.

| | executionTimeMillis | totalDocsExamined | totalKeysExamined |
|---|---|---|---|
| Before (separate `status`, `priority` indexes) | 35ms | 344 | 344 |
| After (`status+priority+createdAt` compound index) | 12ms | 20 | 20 |

With the compound index, `totalDocsExamined` drops to exactly
`nReturned` (20) — the query touches only the documents it actually
returns, instead of scanning 344 candidates to sort and trim down to 20.
This is now the real index defined in
[`internal/tickets/mongo_repository.go`](internal/tickets/mongo_repository.go)
(a standalone `status` index was removed as redundant — MongoDB can serve
status-only queries from a left prefix of the compound index).

## Status / what's next

Built so far: auth + roles, ticket CRUD, MongoDB persistence with tuned
indexes, AI integration via a background worker pool, analytics, structured
logging, Redis caching, gzip compression, unit tests, Docker, Render
deployment config, and a full React frontend (see
[frontend/README.md](frontend/README.md)).

Deliberately not yet built: rate limiting, a real ML/LLM model behind the
AI service. **Note on deployment:** the Go API + AI service run on Render
(see above) — not Vercel, which doesn't support persistent Go servers,
background goroutine workers, or hosting MongoDB. The frontend deploys to
Vercel instead (see frontend/README.md).
