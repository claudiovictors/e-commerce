<div align="center">

# VESTRA

**An essential menswear e-commerce platform, built from scratch in Go.**

`Go 1.26` · `Fiber v3` · `PostgreSQL` · `Fiber Templates` · `Chart.js`

[Storefront](#-screenshots) · [Admin Panel](#-screenshots) · [Getting Started](#-getting-started) · [Configuration](#-configuration)

</div>

---

## About

I built **VESTRA** as a complete, production-oriented e-commerce solution for an essential menswear
brand selling to the Angolan market. The project is a single Go binary backed by PostgreSQL, with a
server-rendered storefront and a fully-featured administration dashboard.

I designed it with three goals in mind:

- **Speed.** Everything is server-side rendered with Go templates, so pages ship as plain HTML with no
  client-side framework overhead. The Fiber stack keeps responses lean and connection reuse efficient.
- **Operability.** Running the store and managing it happen in the same application, which means a single
  deploy, a single database and a single login to hand to the business team.
- **Local market fit.** Payments, currency formatting, provinces and shipping rules are all built for
  Angola — not translated from an international template.

## Screenshots

### Storefront — home

![VESTRA storefront home page](screenshot/img-1.png)

The landing page highlights the featured collection, category entry points and the brand identity.

### Storefront — catalog & product detail

![VESTRA product catalog and product page](screenshot/img-2.png)

The shop supports filtering by category, size, price range and free-text search. Product pages carry a
full image gallery plus size and colour variants, each with its own stock.

### Product — Detalhes

![VESTRA admin dashboard](screenshot/img-3.png)

The dashboard surfaces revenue and sales charts, orders per province, recent orders and low-stock alerts
at a glance.

## Features

### Storefront

| | |
|---|---|
| **Catalog** | Category browsing, product pages, filtering by category / size / price, keyword search |
| **Product media** | Multi-image gallery, size and colour variants with independent stock levels |
| **Cart** | Session-based cart with quantity updates, line removal and live totals |
| **Checkout** | Shipping calculation, free-shipping threshold, promo comparison prices |
| **Payments** | Multicaixa Express (with webhook), Wise international transfer, cash on delivery |
| **Accounts** | Registration, login, order history and account overview |
| **Content** | About page, newsletter subscription, featured product highlighting |

### Admin panel (`/admin`)

| | |
|---|---|
| **Dashboard** | Revenue and sales charts, orders by province, recent activity |
| **Products** | Full CRUD, image management, variants, stock, feature toggle |
| **Categories** | Full CRUD with images and active/inactive state |
| **Orders** | Filtering by status, order detail view, status transitions, payment confirmation |
| **Customers** | Customer list with search and pagination |
| **Inventory** | Low-stock monitoring and inline stock adjustments |
| **Newsletter** | Subscriber list and count |
| **UX** | Search and pagination on every data table |

## Tech stack

- **Backend** — Go 1.26 with [Fiber v3](https://github.com/gofiber/fiber)
- **Database** — PostgreSQL via [pgx v5](https://github.com/jackc/pgx) (connection pooling)
- **Templating** — [gofiber/template/html](https://github.com/gofiber/template)
- **Frontend** — Vanilla HTML, CSS and JavaScript, with [Chart.js](https://www.chartjs.org) in the dashboard
- **Auth** — bcrypt password hashing with server-side sessions

I deliberately avoided a heavy SPA framework and third-party UI kits. The whole front end is
hand-written CSS and a small amount of vanilla JS, which keeps the dependency surface minimal and the
page weight low.

## Architecture

I structured the code as a small, explicit layered monolith — no magic, no DI container:

```
e-commerce/
├── main.go              # App wiring, template funcs, error handler
├── config/              # Environment configuration with sane defaults
├── database/            # Connection pool, schema migration, seed data
├── models/              # Domain structs
├── repositories/        # SQL data access (pooled pgx queries)
├── services/            # Business logic (cart, checkout, auth, payment)
├── handlers/            # HTTP handlers for store and admin
├── middleware/          # Auth guards (customer / admin)
├── routes/              # Route registration
├── utils/               # Currency, date and slug helpers
├── templates/           # layouts, partials, storefront, admin
├── static/              # CSS and JS
└── screenshot/          # README imagery
```

The request flow is always **route → middleware → handler → service → repository → database**.
Business rules never live in handlers, and SQL never lives outside repositories.

The application boots in a single pass: it loads config, opens the pool, runs the migration, seeds
starter data, constructs the services, and registers the routes. Schema management is idempotent, so
restarts are safe.

## Getting started

**Prerequisites:** Go 1.26+ and a running PostgreSQL instance.

```bash
# 1. Install dependencies
go mod download

# 2. Configure the environment
cp .env.example .env
# Edit .env with your PostgreSQL credentials

# 3. Run
go run .
```

The store starts on `http://localhost:8080` and the dashboard on `http://localhost:8080/admin`.

On first boot the application creates the schema and seeds demo products, categories and an admin
account:

| | |
|---|---|
| URL | `http://localhost:8080/admin/login` |
| Email | `admin@vestra.store` |
| Password | `vestra2026` |

> Change these credentials before deploying anywhere public.

## Configuration

All configuration is read from environment variables, with a local `.env` file as a fallback. See
`.env.example` for the full list.

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `8080` | Server port |
| `APP_ENV` | `development` | Runtime environment |
| `APP_URL` | `http://localhost:8080` | Public base URL |
| `APP_SECRET` | `change-me-in-production` | Session/cookie signing secret |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `vestra` | PostgreSQL user |
| `DB_PASSWORD` | — | PostgreSQL password |
| `DB_NAME` | `vestra` | Database name |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `STORE_NAME` | `VESTRA` | Store name shown in the UI |
| `CURRENCY` | `Kz` | Currency label |
| `LOW_STOCK_THRESHOLD` | `10` | Units below which stock is flagged |
| `SHIPPING_PRICE` | `1500` | Flat shipping cost |
| `FREE_SHIPPING_MIN` | `20000` | Order value for free shipping |
| `PAYMENT_SANDBOX` | `true` | Simulates Multicaixa Express locally |
| `PAY_CASH_ENABLED` | `true` | Enable cash on delivery |
| `PAY_MCX_ENABLED` | `true` | Enable Multicaixa Express |
| `PAY_WISE_ENABLED` | `true` | Enable Wise transfer |
| `MCX_*` | — | Multicaixa Express merchant credentials and endpoints |
| `WISE_*` | — | Wise account details shown at checkout |

## Payments

The checkout supports three methods, each individually toggleable:

- **Multicaixa Express** — OAuth-issued token, server-side reference generation and a webhook
  endpoint at `POST /checkout/webhook/mcx` for asynchronous confirmation. With `PAYMENT_SANDBOX=true`
  the flow is simulated locally, so no merchant credentials are needed for development.
- **Wise** — international bank transfer. The customer receives the account name, IBAN and BIC, and
  the customer references the order number. I mark it as paid manually from the dashboard once the
  transfer clears.
- **Cash on delivery** — for customers paying at the door.

## Security

- Passwords are hashed with **bcrypt** at default cost; plain text never touches the database.
- Session cookies are **HTTP-only**, and admin routes sit behind a dedicated auth guard.
- The admin area is fully isolated from customer sessions.
- All SQL uses **parameterised queries** — no string concatenation anywhere in the repositories.
- Secrets live in environment variables and are read through a single config layer.

## Notes and caveats

A few things I know need attention before this goes to production:

- **Sessions are in-memory.** Fine for a single instance, but a shared store is required if I ever
  scale horizontally.
- **Product images are externally hosted** in the seed data. Production needs a durable upload store
  rather than seeded URLs.
- **The seed credentials are public** and must be rotated.

## License

Released under the MIT License. See [LICENSE](LICENSE) for details.

---

<div align="center">
  <sub>Built with Go, PostgreSQL and too much coffee.</sub>
</div>
