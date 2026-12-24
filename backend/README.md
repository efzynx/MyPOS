# MyPOS backend

Standalone Go API for MyPOS. Web and Android clients consume this API and never connect to PostgreSQL directly.

The foundation serves health, brand presets, login, refresh, logout, session listing and revocation, website creation and update, brand update, website settings, payment methods, user management with last-owner protection, profile and password change, master data for categories, units, suppliers, products, and raw materials, and Phase 2 inventory and purchasing: stock balances and movements, adjustments, purchases, partial or full idempotent receiving with landed cost, supplier payable and payments, batches with expiry, balanced purchasing journals, and a warehouse summary. Quantities use integer milli-units (1500 means 1.5 units) and money uses integer minor units. Phase 3 adds the sellable catalog, cashier shifts with reconciliation, atomic idempotent checkout with price and COGS snapshots, split payments and change, receipt snapshots, sales history, owner void, returns, an owner sales summary, and Phase 4 versioned recipes with COGS and margin, atomic idempotent production with waste costing, standalone waste records, stock opname with cutoff snapshot, owner approval, and posted adjustments, made-to-order recipes that deduct ingredients at checkout, and Phase 5 owner accounting: chart of accounts with trial balance, manual journals, operating expenses, credit-sale receivables with partial payments, payables, period close and reopen, sales, profit and loss, cash flow, and owner dashboard reports with CSV export, and Phase 6 device registration with exactly-once offline checkout sync, price and stock conflict detection, human retry or discard resolution, and Phase 7 multi-website readiness: template duplication without operational data, validated configuration export and import, website archive and unarchive, per-website audit logs, and an owner-only consolidated report. Management changes are owner-only and write audit entries. Tenant isolation is enforced by checking website membership in the backend. A website outside the user's memberships is reported as not found.

When `DATABASE_URL` is set, the API uses PostgreSQL through `pgx` and generated `sqlc` queries, and `MYPOS_TOKEN_SECRET` is required. Passwords are stored as bcrypt hashes. Access tokens are short-lived and bound to a server-side session, refresh tokens are opaque, stored only as SHA-256 hashes, rotated on every refresh, and revoked on logout. Presenting a rotated refresh token again revokes the whole session. Login attempts are rate limited per email and client address.

For the web client, login and refresh also set the refresh token as an `httpOnly`, `SameSite=Lax` cookie scoped to `/api/v1/auth`, and the token is omitted from the response body when the request carries `X-MyPOS-Client: web`. Cookie refresh requires that custom header, which a cross-site form cannot set. Logout clears the cookie. Non-web clients such as Android keep using the refresh token in the body. CORS reflects only origins listed in `MYPOS_CORS_ORIGINS` with credentials allowed. Set `MYPOS_COOKIE_SECURE=true` behind HTTPS in production.

When `DATABASE_URL` is not set, the API falls back to in-memory dummy data for local template work. That mode is not production storage.

## Run with PostgreSQL

```bash
export DATABASE_URL=postgres://mypos:mypos@localhost:5432/mypos?sslmode=disable
export MYPOS_TOKEN_SECRET=change-this-secret
go run ./cmd/migrate up
MYPOS_SEED_PASSWORD=change-this-seed-password go run ./cmd/seed
go run ./cmd/api
```

Dummy users are `owner@demo.mypos.local`, `warehouse@demo.mypos.local`, and `cashier@demo.mypos.local` on the demo website, plus `other@demo.mypos.local` on a second dummy website. Their password is the value of `MYPOS_SEED_PASSWORD` used when seeding. Replace or remove dummy users before using the template for a client.

Migrations live in `db/migrations` and run through goose. Queries live in `db/queries`; regenerate the Go code with `sqlc generate` after changing them.

## Run without PostgreSQL

```bash
MYPOS_DUMMY_PASSWORD=change-this-dummy-password go run ./cmd/api
```

## Test

```bash
go test ./...
go vet ./...
```

The PostgreSQL integration test runs only when `MYPOS_TEST_DATABASE_URL` points to a disposable database whose name contains `test`. It drops that database's public schema, runs migrations from zero, seeds dummy data, and checks login, tenant isolation, and role rules:

```bash
MYPOS_TEST_DATABASE_URL=postgres://mypos:mypos@localhost:5432/mypos_test?sslmode=disable go test ./...
```
