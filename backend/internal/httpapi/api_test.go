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
	return New(store.NewSeeded(cfg.DummyPassword), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

type sessionPayload struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	SessionID    string `json:"session_id"`
	Websites     []struct {
		ID string `json:"id"`
	} `json:"websites"`
}

func login(t *testing.T, handler http.Handler, email string) sessionPayload {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": "dummy-password"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload sessionPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.AccessToken == "" || payload.RefreshToken == "" || payload.SessionID == "" {
		t.Fatalf("login payload is missing tokens: %s", rec.Body.String())
	}
	return payload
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

func TestLoginRejectsWrongPassword(t *testing.T) {
	handler := testHandler()
	rec := request(handler, http.MethodPost, "/api/v1/auth/login", "", `{"email":"owner@demo.mypos.local","password":"wrong"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d, want 401", rec.Code)
	}
}

func TestTenantIsolation(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/products", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("own website status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_other/products", owner.AccessToken, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("other website status = %d, want 404", rec.Code)
	}
}

func TestCashierCannotManageMasterData(t *testing.T) {
	handler := testHandler()
	cashier := login(t, handler, "cashier@demo.mypos.local")
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/categories", cashier.AccessToken, `{"name":"Drinks"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cashier create category status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/products", cashier.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("cashier list products status = %d", rec.Code)
	}
}

func TestCreateProductUsesPathWebsite(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/products", owner.AccessToken, `{"website_id":"web_other","sku":"DEMO-002","name":"Second Dummy","price_minor":2000,"cost_minor":1000,"track_stock":true}`)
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

func TestRefreshRotatesAndReuseRevokesSession(t *testing.T) {
	handler := testHandler()
	session := login(t, handler, "owner@demo.mypos.local")

	body, _ := json.Marshal(map[string]string{"refresh_token": session.RefreshToken})
	rec := request(handler, http.MethodPost, "/api/v1/auth/refresh", "", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var rotated sessionPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &rotated); err != nil {
		t.Fatal(err)
	}
	if rotated.RefreshToken == "" || rotated.RefreshToken == session.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	if rotated.SessionID != session.SessionID {
		t.Fatal("refresh should keep the same session")
	}

	// Presenting the rotated-out token again revokes the whole session.
	rec = request(handler, http.MethodPost, "/api/v1/auth/refresh", "", string(body))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh reuse status = %d, want 401", rec.Code)
	}
	body, _ = json.Marshal(map[string]string{"refresh_token": rotated.RefreshToken})
	rec = request(handler, http.MethodPost, "/api/v1/auth/refresh", "", string(body))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after reuse revocation status = %d, want 401", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/me", rotated.AccessToken, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("access token after revocation status = %d, want 401", rec.Code)
	}
}

func TestLogoutRevokesAccessAndRefresh(t *testing.T) {
	handler := testHandler()
	session := login(t, handler, "owner@demo.mypos.local")
	if rec := request(handler, http.MethodPost, "/api/v1/auth/logout", session.AccessToken, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/me", session.AccessToken, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout status = %d, want 401", rec.Code)
	}
	body, _ := json.Marshal(map[string]string{"refresh_token": session.RefreshToken})
	if rec := request(handler, http.MethodPost, "/api/v1/auth/refresh", "", string(body)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status = %d, want 401", rec.Code)
	}
}

func TestSessionsListAndRevoke(t *testing.T) {
	handler := testHandler()
	first := login(t, handler, "owner@demo.mypos.local")
	second := login(t, handler, "owner@demo.mypos.local")

	rec := request(handler, http.MethodGet, "/api/v1/auth/sessions", second.AccessToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("sessions status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Data []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data) != 2 {
		t.Fatalf("sessions = %d, want 2", len(payload.Data))
	}

	rec = request(handler, http.MethodDelete, "/api/v1/auth/sessions/"+first.SessionID, second.AccessToken, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("revoke session status = %d", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/me", first.AccessToken, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session access status = %d, want 401", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/me", second.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("current session access status = %d, want 200", rec.Code)
	}
}
