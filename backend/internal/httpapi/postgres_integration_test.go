package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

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

	// Inventory and purchasing flow against PostgreSQL. The seed supplier
	// and product IDs are UUIDs, so read them from the API first.
	suppliersRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/suppliers", owner.AccessToken, "")
	productsRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/products", owner.AccessToken, "")
	var suppliers, products struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(suppliersRec.Body.Bytes(), &suppliers); err != nil || len(suppliers.Data) == 0 {
		t.Fatalf("seed suppliers missing: %v %s", err, suppliersRec.Body.String())
	}
	if err := json.Unmarshal(productsRec.Body.Bytes(), &products); err != nil || len(products.Data) == 0 {
		t.Fatalf("seed products missing: %v %s", err, productsRec.Body.String())
	}
	purchaseBody := `{"supplier_id":"` + suppliers.Data[0].ID + `","number":"PO-PG-1","shipping_minor":5000,"items":[{"item_type":"product","item_id":"` + products.Data[0].ID + `","quantity_ordered_milli":10000,"unit_cost_minor":6000}]}`
	purchaseRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/purchases", owner.AccessToken, purchaseBody)
	if purchaseRec.Code != http.StatusCreated {
		t.Fatalf("create purchase status = %d, body = %s", purchaseRec.Code, purchaseRec.Body.String())
	}
	var purchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(purchaseRec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	receiveBody := `{"idempotency_key":"pg-recv-1","items":[{"purchase_item_id":"` + purchase.Items[0].ID + `","quantity_milli":10000,"batch_code":"PG1","expires_at":"2027-01-31"}]}`
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/purchases/"+purchase.ID+"/receive", owner.AccessToken, receiveBody); rec.Code != http.StatusCreated {
		t.Fatalf("receive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/purchases/"+purchase.ID+"/receive", owner.AccessToken, receiveBody); rec.Code != http.StatusOK {
		t.Fatalf("replay receive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	summaryRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/inventory/summary", owner.AccessToken, "")
	var summary struct {
		TotalValueMinor int64 `json:"total_value_minor"`
		PayableMinor    int64 `json:"payable_minor"`
	}
	if err := json.Unmarshal(summaryRec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.TotalValueMinor != 65000 || summary.PayableMinor != 65000 {
		t.Fatalf("summary = %+v, want value and payable 65000", summary)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/purchases/"+purchase.ID+"/payments", owner.AccessToken, `{"amount_minor":65000}`); rec.Code != http.StatusCreated {
		t.Fatalf("payment status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// POS flow against PostgreSQL: cashier shift, checkout, replay, close.
	pgCashier := login(t, handler, "cashier@demo.mypos.local")
	methodsRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/payment-methods", owner.AccessToken, "")
	var methods struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(methodsRec.Body.Bytes(), &methods); err != nil || len(methods.Data) == 0 {
		t.Fatalf("payment methods missing: %v %s", err, methodsRec.Body.String())
	}
	shiftRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/shifts", pgCashier.AccessToken, `{"opening_cash_minor":50000}`)
	if shiftRec.Code != http.StatusCreated {
		t.Fatalf("open shift status = %d, body = %s", shiftRec.Code, shiftRec.Body.String())
	}
	var shift struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(shiftRec.Body.Bytes(), &shift); err != nil {
		t.Fatal(err)
	}
	// Seed product price is 1000000 minor and tax was enabled above at
	// 1100 bps, so one unit totals 1110000 minor.
	checkoutBody := `{"idempotency_key":"pg-sale-1","items":[{"product_id":"` + products.Data[0].ID + `","quantity_milli":1000}],"payments":[{"payment_method_id":"` + methods.Data[0].ID + `","amount_minor":1110000,"tendered_minor":1110000}]}`
	saleRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/sales", pgCashier.AccessToken, checkoutBody)
	if saleRec.Code != http.StatusCreated {
		t.Fatalf("checkout status = %d, body = %s", saleRec.Code, saleRec.Body.String())
	}
	var sale struct {
		Number     string `json:"number"`
		TotalMinor int64  `json:"total_minor"`
		COGSMinor  int64  `json:"cogs_minor"`
	}
	if err := json.Unmarshal(saleRec.Body.Bytes(), &sale); err != nil {
		t.Fatal(err)
	}
	if sale.TotalMinor != 1110000 || sale.COGSMinor != 6500 || sale.Number == "" {
		t.Fatalf("sale = %+v, want total 1110000 cogs 6500 with number", sale)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/sales", pgCashier.AccessToken, checkoutBody); rec.Code != http.StatusOK {
		t.Fatalf("replay checkout status = %d, body = %s", rec.Code, rec.Body.String())
	}
	closeRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/shifts/"+shift.ID+"/close", pgCashier.AccessToken, `{"counted_cash_minor":1160000}`)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("close shift status = %d, body = %s", closeRec.Code, closeRec.Body.String())
	}
	var closed struct {
		ExpectedCashMinor int64 `json:"expected_cash_minor"`
		VarianceMinor     int64 `json:"variance_minor"`
	}
	if err := json.Unmarshal(closeRec.Body.Bytes(), &closed); err != nil {
		t.Fatal(err)
	}
	if closed.ExpectedCashMinor != 1160000 || closed.VarianceMinor != 0 {
		t.Fatalf("closed shift = %+v, want expected 1160000 variance 0", closed)
	}

	// Recipe, production, waste, and opname against PostgreSQL. Buy raw
	// material stock first.
	rawRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/raw-materials", owner.AccessToken, "")
	var rawMaterials struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rawRec.Body.Bytes(), &rawMaterials); err != nil || len(rawMaterials.Data) == 0 {
		t.Fatalf("seed raw materials missing: %v %s", err, rawRec.Body.String())
	}
	rawPurchaseBody := `{"supplier_id":"` + suppliers.Data[0].ID + `","number":"PO-PG-RAW","items":[{"item_type":"raw_material","item_id":"` + rawMaterials.Data[0].ID + `","quantity_ordered_milli":100000,"unit_cost_minor":100000}]}`
	rawPurchaseRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/purchases", owner.AccessToken, rawPurchaseBody)
	var rawPurchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rawPurchaseRec.Body.Bytes(), &rawPurchase); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/purchases/"+rawPurchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"pg-raw-recv","items":[{"purchase_item_id":"`+rawPurchase.Items[0].ID+`","quantity_milli":100000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("receive raw status = %d, body = %s", rec.Code, rec.Body.String())
	}
	recipeBody := `{"product_id":"` + products.Data[0].ID + `","yield_milli":10000,"additional_cost_minor":50000,"activate":true,"items":[{"raw_material_id":"` + rawMaterials.Data[0].ID + `","quantity_milli":5000}]}`
	recipeRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/recipes", owner.AccessToken, recipeBody)
	if recipeRec.Code != http.StatusCreated {
		t.Fatalf("create recipe status = %d, body = %s", recipeRec.Code, recipeRec.Body.String())
	}
	var recipe struct {
		ID            string `json:"id"`
		UnitCostMinor int64  `json:"unit_cost_minor"`
	}
	if err := json.Unmarshal(recipeRec.Body.Bytes(), &recipe); err != nil {
		t.Fatal(err)
	}
	if recipe.UnitCostMinor != 55000 {
		t.Fatalf("recipe HPP = %d, want 55000", recipe.UnitCostMinor)
	}
	productionBody := `{"recipe_id":"` + recipe.ID + `","idempotency_key":"pg-prod-1","batches_milli":2000,"actual_yield_milli":18000,"waste_milli":2000}`
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/productions", owner.AccessToken, productionBody); rec.Code != http.StatusCreated {
		t.Fatalf("production status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/productions", owner.AccessToken, productionBody); rec.Code != http.StatusOK {
		t.Fatalf("replay production status = %d, body = %s", rec.Code, rec.Body.String())
	}
	opnameRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/opname", owner.AccessToken, `{"note":"pg"}`)
	if opnameRec.Code != http.StatusCreated {
		t.Fatalf("create opname status = %d, body = %s", opnameRec.Code, opnameRec.Body.String())
	}
	var session struct {
		ID    string `json:"id"`
		Items []struct {
			ID                  string `json:"id"`
			SystemQuantityMilli int64  `json:"system_quantity_milli"`
		} `json:"items"`
	}
	if err := json.Unmarshal(opnameRec.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	counts := ""
	for _, item := range session.Items {
		if counts != "" {
			counts += ","
		}
		counts += `{"opname_item_id":"` + item.ID + `","counted_quantity_milli":` + strconv.FormatInt(item.SystemQuantityMilli, 10) + `}`
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/opname/"+session.ID+"/counts", owner.AccessToken, `{"counts":[`+counts+`]}`); rec.Code != http.StatusOK {
		t.Fatalf("count opname status = %d, body = %s", rec.Code, rec.Body.String())
	}
	for _, action := range []string{"submit", "approve", "post"} {
		if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/opname/"+session.ID+"/"+action, owner.AccessToken, ""); rec.Code != http.StatusOK {
			t.Fatalf("opname %s status = %d, body = %s", action, rec.Code, rec.Body.String())
		}
	}
	// Accounting and reports against PostgreSQL.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/expenses", owner.AccessToken,
		`{"category":"utilities","amount_minor":200000,"note":"electricity"}`); rec.Code != http.StatusCreated {
		t.Fatalf("expense status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/journals/manual", owner.AccessToken,
		`{"memo":"owner capital","lines":[{"account_code":"1100","debit_minor":1000000},{"account_code":"3100","credit_minor":1000000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("manual journal status = %d, body = %s", rec.Code, rec.Body.String())
	}
	chartRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/reports/chart-of-accounts", owner.AccessToken, "")
	var chart struct {
		Balanced bool `json:"balanced"`
	}
	if err := json.Unmarshal(chartRec.Body.Bytes(), &chart); err != nil {
		t.Fatal(err)
	}
	if !chart.Balanced {
		t.Fatal("trial balance is not balanced")
	}
	dashboardRec := request(handler, http.MethodGet, "/api/v1/websites/"+websiteID+"/reports/owner-dashboard", owner.AccessToken, "")
	if dashboardRec.Code != http.StatusOK {
		t.Fatalf("owner dashboard status = %d, body = %s", dashboardRec.Code, dashboardRec.Body.String())
	}
	period := time.Now().UTC().Format("2006-01")
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/periods/close", owner.AccessToken,
		`{"period":"`+period+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("close period status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/expenses", owner.AccessToken,
		`{"category":"other","amount_minor":1000}`); rec.Code != http.StatusConflict {
		t.Fatalf("expense in closed period status = %d, want 409", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/periods/reopen", owner.AccessToken,
		`{"period":"`+period+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("reopen period status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// Offline sync against PostgreSQL: register a device, accept one
	// offline checkout, and replay it without a duplicate sale.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/shifts", owner.AccessToken, `{"opening_cash_minor":0}`); rec.Code != http.StatusCreated {
		t.Fatalf("owner shift status = %d, body = %s", rec.Code, rec.Body.String())
	}
	deviceRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/devices", owner.AccessToken,
		`{"name":"Tablet","platform":"android","client_device_id":"pg-tablet-1"}`)
	if deviceRec.Code != http.StatusCreated {
		t.Fatalf("register device status = %d, body = %s", deviceRec.Code, deviceRec.Body.String())
	}
	var device struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(deviceRec.Body.Bytes(), &device); err != nil {
		t.Fatal(err)
	}
	batch := `{"device_id":"` + device.ID + `","operations":[{"client_operation_id":"pg-op-1","type":"sale_checkout","payload":{"items":[{"product_id":"` + products.Data[0].ID + `","quantity_milli":1000}],"payments":[{"payment_method_id":"` + methods.Data[0].ID + `","amount_minor":1110000,"tendered_minor":1110000}]}}]}`
	for attempt := 0; attempt < 2; attempt++ {
		syncRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/sync/batch", owner.AccessToken, batch)
		if syncRec.Code != http.StatusOK {
			t.Fatalf("sync batch status = %d, body = %s", syncRec.Code, syncRec.Body.String())
		}
		var result struct {
			Data []struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if err := json.Unmarshal(syncRec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if len(result.Data) != 1 || result.Data[0].Status != "accepted" {
			t.Fatalf("sync result = %+v", result.Data)
		}
	}
	// Multi-website against PostgreSQL: duplicate as template, archive,
	// unarchive, and consolidated report.
	duplicateRec := request(handler, http.MethodPost, "/api/v1/websites/"+websiteID+"/duplicate", owner.AccessToken,
		`{"name":"PG Duplicate","slug":"pg-duplicate","copy_master_data":true}`)
	if duplicateRec.Code != http.StatusCreated {
		t.Fatalf("duplicate status = %d, body = %s", duplicateRec.Code, duplicateRec.Body.String())
	}
	var duplicated struct {
		Website struct {
			ID string `json:"id"`
		} `json:"website"`
	}
	if err := json.Unmarshal(duplicateRec.Body.Bytes(), &duplicated); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+duplicated.Website.ID+"/archive", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("archive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+duplicated.Website.ID+"/products", owner.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("archived products status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+duplicated.Website.ID+"/unarchive", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("unarchive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	consolidatedRec := request(handler, http.MethodGet, "/api/v1/reports/consolidated", owner.AccessToken, "")
	if consolidatedRec.Code != http.StatusOK {
		t.Fatalf("consolidated status = %d, body = %s", consolidatedRec.Code, consolidatedRec.Body.String())
	}
	var consolidated struct {
		Websites []struct {
			Slug string `json:"slug"`
		} `json:"websites"`
	}
	if err := json.Unmarshal(consolidatedRec.Body.Bytes(), &consolidated); err != nil {
		t.Fatal(err)
	}
	if len(consolidated.Websites) < 2 {
		t.Fatalf("consolidated websites = %+v", consolidated.Websites)
	}
}
