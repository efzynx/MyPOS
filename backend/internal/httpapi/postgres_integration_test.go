package httpapi

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	migrations "github.com/efzynx/MyPOS/backend/db"
	"github.com/efzynx/MyPOS/backend/internal/config"
	"github.com/efzynx/MyPOS/backend/internal/postgres"
	"github.com/efzynx/MyPOS/backend/internal/seed"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Runs only against a disposable database whose name contains "test".
// Example: MYPOS_TEST_DATABASE_URL=postgres://mypos@localhost:5432/mypos_test?sslmode=disable go test ./...
func TestPostgresFoundationFlow(t *testing.T) {
	databaseURL := os.Getenv("MYPOS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("MYPOS_TEST_DATABASE_URL is not set")
	}
	parsed, err := url.Parse(databaseURL)
	if err != nil || !strings.Contains(strings.TrimPrefix(parsed.Path, "/"), "test") {
		t.Fatalf("MYPOS_TEST_DATABASE_URL must point to a disposable test database")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	goose.SetBaseFS(migrations.Migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// Start from an empty schema so the test proves migrations run from zero.
	if _, err := db.ExecContext(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpContext(ctx, db, "migrations"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	repo, err := postgres.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if err := seed.Dummy(ctx, repo.Queries(), "dummy-password"); err != nil {
		t.Fatalf("seed: %v", err)
	}

	cfg := config.Config{TokenSecret: "test-secret"}
	handler := New(repo, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	owner := login(t, handler, "owner@demo.mypos.local")
	if len(owner.Websites) != 1 {
		t.Fatalf("owner websites = %d, want 1", len(owner.Websites))
	}
	websiteID := owner.Websites[0].ID
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/products", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("products status = %d, body = %s", rec.Code, rec.Body.String())
	}
	other := login(t, handler, "other@demo.mypos.local")
	otherWebsiteID := other.Websites[0].ID
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+otherWebsiteID+"/products", owner.AccessToken, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("other website status = %d, want 404", rec.Code)
	}
	cashier := login(t, handler, "cashier@demo.mypos.local")
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/categories", cashier.AccessToken, `{"name":"Drinks"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier create category status = %d, want 403", rec.Code)
	}

	// Management flow against PostgreSQL.
	if rec := request(handler, http.MethodPatch, "/api/v1/websites/"+websiteID+"/settings", owner.AccessToken, `{"tax_enabled":true}`); rec.Code != http.StatusOK {
		t.Fatalf("update settings status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/users", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("list users status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/users", owner.AccessToken, `{"name":"PG Cashier","email":"pg@demo.mypos.local","password":"pg-password","role":"cashier"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create user status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites", other.AccessToken, `{"name":"Takeover","slug":"demo"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate slug status = %d, want 409", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites", owner.AccessToken, `{"name":"PG Second","slug":"pg-second"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create website status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
