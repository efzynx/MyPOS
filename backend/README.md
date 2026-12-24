# MyPOS backend

Standalone Go API for MyPOS. Web and Android clients consume this API and never connect to PostgreSQL directly.

The foundation serves health, brand presets, login, refresh, logout, session listing and revocation, website creation and update, brand update, website settings, payment methods, user management with last-owner protection, profile and password change, and master data for categories, units, suppliers, products, and raw materials. Management changes are owner-only and write audit entries. Tenant isolation is enforced by checking website membership in the backend. A website outside the user's memberships is reported as not found.

When `DATABASE_URL` is set, the API uses PostgreSQL through `pgx` and generated `sqlc` queries, and `MYPOS_TOKEN_SECRET` is required. Passwords are stored as bcrypt hashes. Access tokens are short-lived and bound to a server-side session, refresh tokens are opaque, stored only as SHA-256 hashes, rotated on every refresh, and revoked on logout. Presenting a rotated refresh token again revokes the whole session. Login attempts are rate limited per email and client address.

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
