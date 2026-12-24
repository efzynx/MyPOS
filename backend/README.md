# MyPOS backend

Standalone Go API for MyPOS. Web and Android clients consume this API and never connect to PostgreSQL directly.

The foundation scaffold serves health, brand presets, dummy login, website membership, brand, and master data for categories, units, suppliers, products, and raw materials. Tenant isolation is enforced by checking website membership in the backend. A website outside the user's memberships is reported as not found.

The current store is in-memory seed data so the rules can be tested before the PostgreSQL repository is wired in. The PostgreSQL schema lives in `db/migrations`, and the matching `sqlc` queries live in `db/queries`. Do not treat the dummy login as production authentication. Real password hashing, refresh-token rotation, and session revocation still need to be implemented with the PostgreSQL user store.

## Run locally

```bash
MYPOS_TOKEN_SECRET=change-this-secret \
MYPOS_DUMMY_PASSWORD=change-this-dummy-password \
go run ./cmd/api
```

Dummy users are `owner@demo.mypos.local`, `warehouse@demo.mypos.local`, and `cashier@demo.mypos.local`. Their password is the value of `MYPOS_DUMMY_PASSWORD`. Login stays disabled when the token secret or dummy password is not set.

## Test

```bash
go test ./...
go vet ./...
```
