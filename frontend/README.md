# SupportIQ Frontend

React + TypeScript + Tailwind CSS dashboard for the SupportIQ API. Navy/white
theme, role-aware navigation, toast notifications on every action, and live
polling that picks up AI ticket analysis as it lands in the background.

## Stack

- Vite + React 18 + TypeScript
- Tailwind CSS v4 (custom navy theme in `src/index.css`)
- React Router v7
- TanStack Query (data fetching, caching, polling)
- Axios (with a request interceptor for the JWT and a response interceptor
  that logs out on 401)
- Sonner (toast notifications)

## Running locally

Requires the Go API running (see the root [README](../README.md)).

```bash
cp .env.example .env
# .env: VITE_API_URL=http://localhost:8080 (or your deployed API URL)
npm install
npm run dev
```

Opens on http://localhost:5173.

## Pages

- `/login`, `/register` — auth, redirects to `/` on success
- `/` — ticket list, filterable by status/priority, paginated, create-ticket
  modal. Polls every 3s for tickets still missing AI analysis.
- `/tickets/:id` — full ticket detail, AI analysis card, status/priority
  controls for agents/admins, delete for admins
- `/analytics` — admin only, stat cards + breakdowns from
  `/api/v1/analytics/summary`
- `/users` — admin only, list of all users with a role-change dropdown per
  row (promotes via `PATCH /api/v1/users/:id/role`)

Route access is enforced client-side via `ProtectedRoute` (redirects to
`/login` if unauthenticated, to `/` if the role doesn't match), matching
the server-side role checks — the server is still the actual authority,
this is just UX.

## Deploying to Vercel

1. In Vercel: **New Project** → import the `SupportIQ` GitHub repo.
2. Set the project's **Root Directory** to `frontend` (this is a monorepo —
   the Go API lives at the repo root, the frontend is a subdirectory).
3. Vercel auto-detects Vite; framework preset should show "Vite".
4. Add an environment variable: `VITE_API_URL` = your deployed Render API
   URL (e.g. `https://supportiq-api-jtmv.onrender.com`).
5. Deploy.

`vercel.json` in this directory adds the SPA fallback rewrite rule
(`/* → /index.html`) — without it, refreshing on a deep link like
`/tickets/abc123` would 404 instead of loading the app.
