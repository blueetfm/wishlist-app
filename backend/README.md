# Wishlist API (Backend)

Go REST API for the Wishlist app: wishlists, items, claims, split-interest,
Open Graph embeds, comments, and public shared wishlists.

## Stack

Go 1.26+ · `net/http` · Supabase (Postgres + Auth)

## Setup

```bash
go mod tidy
go run ./cmd/api
```

Create `backend/.env`:

```bash
PORT=8080
SUPABASE_URL=https://<your-project>.supabase.co
DATABASE_URL=postgres://<user>:<password>@<host>:5432/<database>
```

`SUPABASE_JWKS_URL` is optional (derived from `SUPABASE_URL` if unset).

`TRUSTED_IP_HEADER` is optional: when deployed behind a reverse proxy, set it
to the header the proxy puts the real client IP in (e.g. `X-Forwarded-For`),
so public routes are rate limited per client rather than per proxy. Leave it
unset otherwise, or clients could fake their IP.

## API

Full contract in [`docs/swagger.yaml`](docs/swagger.yaml). All endpoints
require a Supabase bearer token except `/shared/{shareToken}`.

## Build & test

```bash
go build ./cmd/api
go test ./...
```

