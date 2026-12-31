# Chirpy

A small Twitter-like REST API written in Go. Users can sign up, log in, and post, list and delete short messages called chirps.

Built with the standard library's `net/http`, PostgreSQL, [sqlc](https://sqlc.dev) and [goose](https://github.com/pressly/goose). Passwords are hashed with Argon2id, and authentication uses JWTs with refresh tokens.

## Setup

You need Go 1.27.5+, PostgreSQL and goose. sqlc is only needed if you change the SQL queries, and [air](https://github.com/air-verse/air) only for live reload.

1. Create a PostgreSQL database called `chirpy`.

2. Create a `.env` file in the project root:

   ```env
   DB_URL=postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable
   PLATFORM=dev
   JWT_SECRET=your-secret
   POLKA_KEY=your-webhook-key
   ```

   You can generate a secret with `openssl rand -base64 64 | tr -d '\n'`.

3. Run the migrations and start the server:

   ```sh
   make migrate-up
   make run
   ```

The server listens on `http://localhost:8080`.

## API

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/api/users` | | Create a user |
| `PUT` | `/api/users` | JWT | Update your email and password |
| `POST` | `/api/login` | | Get an access token and a refresh token |
| `POST` | `/api/refresh` | Refresh token | Get a new access token |
| `POST` | `/api/revoke` | Refresh token | Revoke a refresh token |
| `POST` | `/api/chirps` | JWT | Post a chirp (max 140 bytes) |
| `GET` | `/api/chirps` | | List chirps |
| `GET` | `/api/chirps/{id}` | | Get one chirp |
| `DELETE` | `/api/chirps/{id}` | JWT | Delete your own chirp |
| `POST` | `/api/polka/webhooks` | API key | Upgrade a user to Chirpy Red |
| `GET` | `/api/healthz` | | Health check |
| `GET` | `/admin/metrics` | | File server visit count |
| `POST` | `/admin/reset` | | Delete all users and their chirps (`PLATFORM=dev` only) |

Send JWTs and refresh tokens as `Authorization: Bearer <token>`, and the webhook key as `Authorization: ApiKey <key>`. Access tokens last 1 hour and refresh tokens 60 days.

`GET /api/chirps` accepts two optional query parameters:

- `author_id`: only return chirps by this user
- `sort`: `asc` (default) or `desc`, by creation time

### Example

```sh
curl -X POST http://localhost:8080/api/chirps \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"body": "Hello, Chirpy!"}'
```

## Development

| Command | Description |
|---|---|
| `make dev` | Run with live reload |
| `make check` | Format, vet and test |
| `make generate` | Regenerate the database code with sqlc |
| `make migrate-status` | Show migration status |
| `make migrate-down` | Roll back the latest migration |
