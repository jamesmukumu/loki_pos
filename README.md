# Loki POS

Loki POS is a point-of-sale application being built with Go and Laravel for Go. It combines a Go backend with PostgreSQL persistence and an Inertia-powered React frontend.

The repository currently contains the application foundation: configuration, routing, database migrations, user/authentication models, sessions, cache, queues, seeders, and the initial frontend shell. Sales, inventory, checkout, payment, receipt, and reporting workflows are planned next and are listed in the roadmap below.

## Technology stack

- Go 1.27
- Laravel for Go `go.laravel.com v0.5.0`
- PostgreSQL
- Inertia.js with React and TypeScript
- Vite Plus for frontend development and builds
- Redis-compatible configuration for cache and queues
- Go's standard testing tools and Laravel Go test helpers

## Current capabilities

The current codebase provides:

- A Laravel Go application bootstrap with PostgreSQL as the database driver.
- Web routing with a welcome page at `/` and a 404 fallback.
- An API version endpoint at `/api/version`.
- A health endpoint at `/up`.
- Session middleware backed by the configured session driver.
- User authentication support through the `User` model.
- User persistence with required identity fields, a `sex` enum, an administrator flag, timestamps, and soft deletes.
- Framework-managed database tables for sessions, cache, cache locks, jobs, failed jobs, job batches, and batch jobs.
- Database factories and seeders for local development.
- A React/Inertia frontend shell with TypeScript and Tailwind-based styling.
- Feature tests for the welcome page and API version endpoint.

## Project structure

```text
bootstrap/              Application bootstrapping and service registration
commands/               Console commands and scheduling
database/
  factories/            Test and development data factories
  migrations/          Database migrations
  schema/              Embedded schema dumps
  seeders/              Database seeders
handlers/               HTTP handlers
jobs/                   Queue job registrations
listeners/              Event listener registrations
models/                 Database models
resources/
  css/                 Application styles
  js/                  React/Inertia frontend
  views/               Server-rendered application shell
routes/                 Web, API, and channel routes
services/               Application service wiring
tests/                  Feature and application tests
```

## Requirements

Install the following before starting development:

- Go 1.27 or a compatible newer Go release.
- Node.js 22.18+, 24.11+, or another version supported by `package.json`.
- npm.
- PostgreSQL running locally or at a reachable development address.
- Redis if Redis-backed cache or queue services are enabled.
- Git.

## Getting started

Clone the repository and enter the project directory:

```bash
git clone https://github.com/jamesmukumu/loki_pos.git
cd loki_pos
```

Create the local environment file from the example:

```bash
cp .env.example .env
```

On Windows PowerShell, use:

```powershell
Copy-Item .env.example .env
```

Edit `.env` with the local PostgreSQL connection details. Never commit `.env`; it is intentionally ignored by Git. The committed `.env.example` contains placeholders and safe development defaults only.

The default database URL format is:

```env
DATABASE_URL=postgres://postgres:<password>@127.0.0.1:5432/lokipos
```

Create the database named in `DATABASE_URL`, then install frontend dependencies:

```bash
npm install
```

## Running the application

Start the Go application directly:

```bash
go run .
```

For development with automatic Go rebuilds and the Vite development server:

```bash
npm run dev
```

The application is normally available at [http://localhost:8000](http://localhost:8000).

The development script starts:

- The Go web server with Air.
- The database queue worker.
- The Vite frontend development server.

## Database migrations and seed data

Authentication pages are available at `/login`, `/register`, `/forgot-password`, and `/reset-password/{token}`. Registration is public and creates non-admin accounts. Login and registration return to `/`; logout is a POST request to `/logout`.

Run `laravel migrate` before registering users. The auth migration allows unverified accounts and empty remember tokens without changing existing account data. With the Go-aware Laravel CLI installed, `laravel dev` starts the development services; `npm run dev` remains available.

Password reset emails use Laravel's queued mail and cache-backed, single-use tokens. The default `MAIL_MAILER=log` logs the email for local development. Configure a real mail transport for delivery and keep a queue worker running (`laravel queue:work`, also started by the development script). Use a shared database or Redis cache in production.

The auth layout follows Nested Nurturers, adapted for Loki POS. Its locally served retail photograph is from [Unsplash](https://images.unsplash.com/photo-1542838132-92c53300491e).

Feature tests require a PostgreSQL server where the database user can create isolated test databases and connect to the `postgres` maintenance database. Tests never migrate the configured development database.

The registered migrations create the application and framework support tables. The users table includes:

- `name`, `email`, `password`, and `phone_number`.
- A `sex` enum with `male`, `female`, `bisexual`, and `rather not say` values.
- An `is_admin` boolean that defaults to `false`.
- Required creation and update timestamps.
- A nullable `deleted_at` timestamp for soft deletes.

Run the Laravel Go migration and seeding commands supported by the installed framework version. A typical local development flow is:

```bash
go run . migrate
go run . db:seed
```

If the local database needs to be rebuilt during development, use the framework's fresh-migration command after confirming that local data can be discarded.

## Frontend commands

Check TypeScript without emitting files:

```bash
npm run types:check
```

Run the configured frontend checks:

```bash
npm run check
```

Build the frontend assets:

```bash
npm run build
```

## Testing

Run the Go test suite:

```bash
go test ./...
```

The current feature tests cover the welcome page and `/api/version`. Database-backed tests should use the configured test database and the project's Laravel Go test helpers.

## API and routes

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/` | Renders the Inertia welcome page. |
| GET | `/api/version` | Returns the Laravel Go framework version. |
| GET | `/up` | Application health endpoint. |

## POS roadmap

The current repository is the foundation for the POS product. Planned product capabilities include:

1. Product and category management.
2. Inventory quantities, stock movements, and low-stock alerts.
3. Cart and checkout workflows.
4. Sales transactions, line items, discounts, taxes, and refunds.
5. Cashier and administrator roles with authorization policies.
6. Payment method recording and payment-provider integrations.
7. Receipt generation and printing-friendly views.
8. Sales, inventory, and cashier reporting.
9. Audit history and operational dashboards.

## Security and configuration

Configuration belongs in environment variables. Do not commit:

- `.env` files containing local credentials.
- Database passwords or connection strings with passwords.
- API keys, access tokens, webhook secrets, or signing secrets.
- Private keys, certificates, or generated credentials.

Use `.env.example` as the safe template for required configuration. If a secret is accidentally committed, revoke or rotate it immediately, remove it from the affected history, and verify that it is no longer present in the repository.

## License

This project is distributed under the license in [LICENSE.md](LICENSE.md).
