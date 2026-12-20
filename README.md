# e-roga
A tool for the smart trainer

## Local development with Docker Compose

By default, the API uses the `prod` profile and PostgreSQL. To run locally with an ephemeral in-memory SQLite database instead, start it with:

```sh
(cd web && npm ci && npm run build)
APP_PROFILE=test go run .
```

The test profile does not require PostgreSQL or `DATABASE_URL`; its data is discarded when the process exits.

Copy `.env.example` to `.env`, change the local PostgreSQL password, then start the services:

```sh
cp .env.example .env
docker compose up --build
```

Compose starts PostgreSQL with a persistent named volume, waits for its healthcheck, then starts the API on `http://localhost:8080`. On startup, the API uses GORM `AutoMigrate` to create or update the workout tables. It connects to the Compose service at `db`, not to `localhost`. PostgreSQL is exposed only on the host loopback interface at port `5432`.

In the `prod` profile, `DATABASE_URL` must be a PostgreSQL connection URL. Compose builds it from `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB`. The committed `.env.example` contains development-only values; keep `.env` out of version control and use your deployment platform's secret management for real credentials. URL-encode any special characters in the password.

`AutoMigrate` is convenient while the schema is evolving, but it does not replace a versioned migration system for data transformations or destructive schema changes. Do not use `docker compose down -v` unless you intend to delete the local database volume and its data.
