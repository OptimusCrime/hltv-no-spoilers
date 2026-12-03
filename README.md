# hltv-no-spoilers

A simple website for browsing a team's matches on HLTV.org without risking spoilers. Matches are hidden
until you reveal them, one at a time from a starting point you choose, and each match's map VODs are
revealed one at a time too.

## Backend

Go, in `backend/`. It fetches pages from HLTV (through a Cloudflare-aware scraper) and returns only the
parts that do not give away a result.

```sh
cd backend
go run ./cmd/server   # listens on :8182
go test ./...
```

Configuration is read from the environment; every setting has a default:

| Variable      | Default | Meaning                                  |
| ------------- | ------- | ---------------------------------------- |
| `PORT`        | `8182`  | Port to listen on                        |
| `CORS_ORIGIN` | `*`     | Allowed origin for browser requests      |
| `LOG_LEVEL`   | `info`  | `debug`, `info`, `warn` or `error`       |
| `LOG_FORMAT`  | `json`  | `json`, or `text` for local development |

API:

- `GET /v1/search?term=vita`: teams matching a name
- `GET /v1/team/{teamId}/matches`: a team's recent matches, grouped by day
- `GET /v1/match/{matchId}?uri={slug}`: a match's per-map VODs
- `GET /v1/health`

The HTML parsing lives in `internal/hltv` and is tested against trimmed copies of real HLTV pages in
`internal/hltv/testdata`. When HLTV changes its markup, refresh those files and the tests show what broke.

## Frontend

React, Vite, Tailwind CSS 4 and shadcn/ui, in `frontend/`.

```sh
cd frontend
npm install
npm run dev     # http://localhost:3000, proxies /v1 to the backend on :8182
npm test
npm run lint
npm run build
```

Production builds call `https://hltv.optimuscrime.net`; set `VITE_API_BASE_URL` to point elsewhere.
