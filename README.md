# Loki POS

Loki POS is a point-of-sale application being built with Go and Laravel for Go. It combines a Go backend with MySQL persistence and an Inertia-powered React frontend.

The repository currently contains the application foundation: configuration, routing, database migrations, user/authentication models, sessions, cache, queues, seeders, and the initial frontend shell. Sales, inventory, checkout, payment, receipt, and reporting workflows are planned next and are listed in the roadmap below.

## Technology stack

- Go 1.27
- Laravel for Go `go.laravel.com v0.5.0`
- MySQL
- Inertia.js with React and TypeScript
- Vite Plus for frontend development and builds
- Redis-compatible configuration for cache and queues
- Go's standard testing tools and Laravel Go test helpers

## Current capabilities

The current codebase provides:

- A Laravel Go application bootstrap with MySQL as the database driver.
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
- MySQL running locally or at a reachable development address.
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

Edit `.env` with the local MySQL connection details. Never commit `.env`; it is intentionally ignored by Git. The committed `.env.example` contains placeholders and safe development defaults only.

The default database URL format is:

```env
DATABASE_URL=mysql://user:<password>@127.0.0.1:3306/lokipos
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

Authentication pages are available at `/login`, `/register`, `/forgot-password`, and `/reset-password/{token}`. Registration is public and creates non-admin accounts. New accounts and users with incomplete applications are sent to `/applications`; completed accounts return to `/`. Logout is a POST request to `/logout`.

Run `laravel migrate` before registering users. The auth migration allows unverified accounts and empty remember tokens without changing existing account data. With the Go-aware Laravel CLI installed, `laravel dev` starts the development services; `npm run dev` remains available.

Password reset emails use Laravel's queued mail and cache-backed, single-use tokens. The default `MAIL_MAILER=log` logs the email for local development. Configure a real mail transport for delivery and keep a queue worker running (`laravel queue:work`, also started by the development script). Use a shared database or Redis cache in production.

The auth layout follows Nested Nurturers, adapted for Loki POS. Its locally served retail photograph is from [Unsplash](https://images.unsplash.com/photo-1542838132-92c53300491e).

Feature tests require a MySQL server where the database user can create isolated test databases and connect to the configured development database. Tests never migrate the configured development database.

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

### Business applications

Run `laravel migrate`, then `laravel db:seed plans`. The three-step application collects business contacts, operating preferences, and a published seeded plan. Each completed step saves to the server. There is one application per account, owned by the authenticated session; a Snowflake reference is assigned on the first save. Give each running app or worker a distinct `SNOWFLAKE_NODE_ID` (0–1023).

Redux Toolkit manages unsent edits and Redux Persist saves them under an account-specific browser key. Refreshing resumes the server's saved progress plus local unsent edits. Logging out or switching accounts clears local draft data; submitted applications are read-only at `/applications/complete`. Clear a stale-tab conflict with **Reload saved version**, which discards unsaved edits on that device.

Applications use Loki's compact workspace typography: Figtree, 28px headings, 14px fields/body text, 13px labels, and 12px helper text. Keep one focused panel and a short three-step header; avoid additional slogans or decorative copy. Step transitions, progress, selection feedback, and completion checks respect `prefers-reduced-motion` and do not delay validation or saving.

Only published, non-deleted plans can be selected. Submission records a plan selection; it does not charge the user or initiate admin approval. Concurrent page reads use bounded goroutines; transactions, owner/application locks, and revision checks protect writes. The migration preserves existing rows and stops for conflicting owner/reference duplicates rather than removing data. TiDB uses TLS (`?tls=true` in `DATABASE_URL`); the local `SESSION_DRIVER=cookie` avoids the framework's TiDB-incompatible database-session upsert.

Run `npm run test:frontend` for the stepper, reducer, and persistence tests, and `go test -race ./...` for backend behavior and race checks.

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

### PrimeReact and Tailwind

PrimeReact 10 is registered globally through Inertia's `withApp`, including SSR. The Lara base theme and PrimeIcons load from `resources/css/app.css`; `resources/css/ui.css` supplies Loki's shared navy, neutral surfaces, Figtree typography, and pill buttons. CSS layers place PrimeReact before application components and Tailwind utilities.

Import components individually:

```tsx
import Button from '@/components/ui/Button';
import { InputText } from 'primereact/inputtext';

<div className="flex flex-col gap-4 rounded-lg border border-surface-200 p-6">
    <label htmlFor="institution">Institution name</label>
    <InputText id="institution" name="institution_name" className="w-full" />
    <Button type="submit" label="Continue" icon="pi pi-arrow-right" className="w-full" />
</div>
```

Keep submissions inside Inertia's `Form`. Use the shared `Button` for actions and `ActionLink` for Inertia navigation styled as an action. Primary actions use filled navy pills; `variant="secondary"` uses an outlined pill, and `iconOnly` creates a circular control with an accessible label. Use `loading={processing}` on buttons and `invalid={Boolean(errors.field)}` on inputs. Theme-linked Tailwind utilities include `bg-primary`, `text-primary-contrast`, and `border-surface-200`.

The shared `ThemeProvider` applies the homepage's light/dark palettes to marketing, auth, and onboarding. Its toggle persists `loki-pos-theme` and follows the system setting until the user chooses a preference. Add or change brand colors in `ui.css` rather than creating page-specific palettes.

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
