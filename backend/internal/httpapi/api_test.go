package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/efzynx/MyPOS/backend/internal/config"
	"github.com/efzynx/MyPOS/backend/internal/store"
)

func testHandler() http.Handler {
	cfg := config.Config{TokenSecret: "test-secret", DummyPassword: "dummy-password"}
	return New(store.NewSeeded(), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func login(t *testing.T, handler http.Handler, email string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": "dummy-password"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload.AccessToken
}

func request(handler http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndBrandPresets(t *testing.T) {
	handler := testHandler()
	if rec := request(handler, http.MethodGet, "/api/v1/health", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("health status = %d", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/brand-presets", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("presets status = %d", rec.Code)
	}
}

func TestTenantIsolation(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/products", owner, ""); rec.Code != http.StatusOK {
		t.Fatalf("own website status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_other/products", owner, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("other website status = %d, want 404", rec.Code)
	}
}

func TestCashierCannotManageMasterData(t *testing.T) {
	handler := testHandler()
	cashier := login(t, handler, "cashier@demo.mypos.local")
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/categories", cashier, `{"name":"Drinks"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cashier create category status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/products", cashier, ""); rec.Code != http.StatusOK {
		t.Fatalf("cashier list products status = %d", rec.Code)
	}
}

func TestCreateProductUsesPathWebsite(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/products", owner, `{"website_id":"web_other","sku":"DEMO-002","name":"Second Dummy","price_minor":2000,"cost_minor":1000,"track_stock":true}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create product status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var product struct {
		WebsiteID string `json:"website_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatal(err)
	}
	if product.WebsiteID != "web_demo" {
		t.Fatalf("website_id = %q, want web_demo", product.WebsiteID)
	}
}
