# Loki POS

Loki POS is a point-of-sale application being built with Go and Laravel for Go. It combines a Go backend with MySQL persistence and an Inertia-powered React frontend.

The application includes workspace access, catalogue and stock operations, recorded sales, customer credit, supplier finance, reporting and replenishment. Payment-provider integration and a full register remain separate work.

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

## Batch 1: workspace and access management

Batch 1 adds business activation, users and invitations, tenant and branch scoped roles,
branches and locations, independent approvals, and audit history. Catalogue, inventory and
commercial screens use authorized business data.

Apply the forward migrations and synchronize the permission catalogue:

```bash
go run . migrate
go run . db:seed access
```

Assign a distinct `SNOWFLAKE_NODE_ID` (0–1023) to every process that generates IDs,
including web, queue, and maintenance processes. New tables have matching models and
indexed Snowflake references. Existing user and application identifiers are preserved.

After completing onboarding, open `/admin/activation` to create a workspace with its
first branch, location, and protected owner role. Use **Users & Access** for staff,
invitations, roles, approval policies, and audit history; use **Settings** for business,
branch, and location details. Business and branch selectors only expose authorized scopes.
Permission and membership changes take effect on the next request. Ownership transfer is
explicit and transactional; users cannot remove their own access or approve their own requests.

Invitations expire after 48 hours. Resending invalidates the previous link. Configure the
mail transport and run `go run . queue:work` for delivery; the default log mailer writes
messages locally. Invitation tokens are encrypted in queue payloads and stored as digests
in invitation records. Approval records are bound to a document revision; later inventory
workflows must check and consume the matching approval when posting their transactions.

The access feature suite covers tenant isolation, branch scopes, immediate revocation,
invitation expiry and replay, owner safeguards, and independent approval decisions:

```bash
go test ./...
go vet ./...
npm run check
npm run test:frontend
npm run build:ssr
```

## Admin guidance and pending actions

The dashboard and **Pending actions** sidebar badge show live Batch 1 work: approvals
the current member can decide, expired or failed/blocked invitations, and workspace or
stock-location setup gaps. Counts follow business permissions and branch context;
business-wide invitation issues remain visible across branch selections. Resolving the
underlying record removes the task. Inventory statistics remain labelled sample data.

The illustrated welcome guide opens on the first workspace dashboard visit. It supports
Next, Back, skipping, screen links, and replay through **Take a tour**. Progress is stored
per user, workspace, and guide version, so skipping or finishing persists across devices.
The guide and confirmation flows use accessible PrimeReact dialogs rather than native
browser confirmation windows. Run `go run . migrate` to add guide progress and the action
lookup indexes when upgrading an existing environment.

Use **Dashboard walkthrough** (on the dashboard or in the account menu), or **Show me how
to use the dashboard** in the welcome guide, for a practical tour of the real controls.
It highlights each control, opens the relevant sidebar menus, and illustrates the steps
for settings, branches/locations, team access, invitations, approvals, audit, and inventory
previews. **Open page** saves the current step and takes you to that page without submitting
any task. Progress is saved independently from the welcome guide; replay resumes unfinished
walkthroughs. Steps follow the member's current permissions, and sidebar state is restored
when the tour ends. This uses the existing guide-progress table; no new migration is needed.

Action summaries refresh on navigation, focus, and every minute while the page is visible.
The action centre refreshes its list at the same interval. No email reminders or inventory
posting workflows are introduced by these screens.

## Personal profiles

Use **View profile** in the account menu to see your own name, login email, phone number
and account creation date. The account menu keeps Profile and Sign out; guidance remains
available through the header's **Dashboard tour** button.

Only an active owner of the selected business with the protected `profile.update`
permission can edit their own name and phone number. Login email stays read-only.
Staff and administrators have read-only profiles, and profile editing cannot be granted
through custom roles. Personal changes apply across the user's workspaces and are audited
in the business authorizing the update. Account deletion and staff-profile editing are
not exposed. Existing installations should run `go run . db:seed access` to add the new
permission to protected owner roles; no schema migration is required.

## License

This project is distributed under the license in [LICENSE.md](LICENSE.md).


## Batch 3: commercial inventory

Sales supports recorded immediate sales and reserved orders, partial fulfillment and linked returns. Stock and financial posting share a transaction. Customer accounts support limits, overdue blocking, independently approved exceptions and write-offs, invoice allocations, deposit use/refunds and receipt reversals. Supplier finance supports receipt matching, payments, return credits and unapplied-credit allocation. Monetary input uses the business currency; API amounts remain exact integer minor-unit strings.

Reports include current stock, historical movements/valuation, revenue/units/profit rankings, ABC, sell-through, turnover, cover, dead stock, shrinkage, expiry, supplier performance, transit and debt aging. Exports use the private local disk, expire after 24 hours and recheck access on download. Min/max replenishment creates selected draft POs/transfers through normal approval. Late added landed costs retain receipt attribution across stock, sales, returns and fixed dispatch costs.

Apply the forward migrations with `go run . migrate`, keep `queue:work` running, and invoke `schedule:run` every minute. Scheduled work releases expired 15-minute sale reservations, expires exports, checks failed events and abandoned counts, and runs nightly reconciliation/replenishment alerts. Existing customized permission grants are preserved.

### Recovery and operating checks

- Run `go run . commercial:reconcile BUSINESS_ID` to compare stock, customer/supplier ledgers, deposits, holds and allocations. Nightly mismatches block business posting; investigate the immutable source records before repairing projections.
- Run `go run . inventory:rebuild BUSINESS_ID` after resolving the cause. It blocks posting, obtains a business maintenance lock, rebuilds projections and resumes posting only when reconciliation passes. Failure leaves the block in place; never edit posted entries to match a screen.
- Run `go run . inventory:retry BUSINESS_ID EVENT_ID` after correcting a failed worker's configuration or permissions. Event processing is ordered and deduplicated. Failed report jobs remain visible; request a new export if access changed.
- A count frozen for over four hours emits a supervisor warning. Resume or cancel it through its existing authorized stocktake flow; no automatic unfreeze is performed.
- Monitor structured `Stock command completed` logs for latency and errors. Alert on reconciliation mismatches, outbox age above 60 seconds, and a posting failure rate above 1% over five minutes with at least 20 root commands. No external alert destination is configured by this change.
- Before rollout, restore a consistent backup into an isolated staging database, run migrations twice, run commercial reconciliation, rebuild/replay projections and reconcile again. Verify row counts, financial totals and serial custody before a single-business pilot. Never use `migrate:fresh` against application data.

### Batch 3 verification

Database tests require an isolated MySQL account with permission to create test databases. The concurrency suite uses independent connections only after verifying the database is a framework-created test copy. Run the optional scale check with `LOKI_PERFORMANCE=1 go test ./tests/concurrency -run TestCommercialPerformance -count=1 -v`.

Local MySQL 8.4 validation of 50,000 variants, ten branches and twenty concurrent users measured p95 authorized stock lookup at 210 ms and atomic immediate-sale posting at 241 ms over 100 operations. These are local measurements; repeat against the actual TiDB/deployment topology before pilot. Production restore, external alert routing and pilot approval remain deployment gates.
