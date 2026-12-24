package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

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

func TestOwnerManagesWebsiteBrandAndSettings(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	if rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo", cashier.AccessToken, `{"name":"Nope"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier update website status = %d, want 403", rec.Code)
	}
	rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo", owner.AccessToken, `{"name":"Demo Store Updated","locale":"id"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner update website status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(handler, http.MethodPut, "/api/v1/websites/web_demo/brand", owner.AccessToken, `{"name":"MyPOS Blue","initials":"MP","tagline":"Updated","accent_color":"#175cd3","receipt_header":"MYPOS","receipt_footer":"Thank you"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner update brand status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPut, "/api/v1/websites/web_demo/brand", owner.AccessToken, `{"name":"Bad","initials":"MP","accent_color":"#ffffff"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("low contrast brand status = %d, want 422", rec.Code)
	}
	rec = request(handler, http.MethodPatch, "/api/v1/websites/web_demo/settings", owner.AccessToken, `{"tax_enabled":true,"tax_rate_bps":1100,"allow_negative_stock":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner update settings status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/settings", cashier.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("cashier read settings status = %d", rec.Code)
	}
	if rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo/settings", cashier.AccessToken, `{"tax_enabled":false}`); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier update settings status = %d, want 403", rec.Code)
	}
}

func TestCreateWebsiteFromTemplate(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	rec := request(handler, http.MethodPost, "/api/v1/websites", owner.AccessToken, `{"name":"Second Store","slug":"second-store","brand":{"name":"Second Brand","initials":"SB","accent_color":"#6941c6"}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create website status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Website struct {
			ID   string `json:"id"`
			Slug string `json:"slug"`
		} `json:"website"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+payload.Website.ID+"/products", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("new website products status = %d", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+payload.Website.ID+"/payment-methods", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("new website payment methods status = %d", rec.Code)
	}
	// An existing slug must conflict, never grant access to that website.
	other := login(t, handler, "other@demo.mypos.local")
	if rec := request(handler, http.MethodPost, "/api/v1/websites", other.AccessToken, `{"name":"Takeover","slug":"demo"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate slug status = %d, want 409", rec.Code)
	}
}

func TestUserManagementAndLastOwner(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/users", cashier.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier list users status = %d, want 403", rec.Code)
	}
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/users", owner.AccessToken, `{"name":"New Cashier","email":"new@demo.mypos.local","password":"new-password","role":"cashier"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	// The new user can log in with the initial password.
	body, _ := json.Marshal(map[string]string{"email": "new@demo.mypos.local", "password": "new-password"})
	if rec := request(handler, http.MethodPost, "/api/v1/auth/login", "", string(body)); rec.Code != http.StatusOK {
		t.Fatalf("new user login status = %d", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/users", owner.AccessToken, `{"name":"Dup","email":"new@demo.mypos.local","role":"cashier"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate member status = %d, want 409", rec.Code)
	}

	// The only owner cannot be demoted, deactivated, or removed, and
	// cannot change their own role either.
	if rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo/users/usr_owner", owner.AccessToken, `{"role":"cashier"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("self demotion status = %d, want 422", rec.Code)
	}
	// Promote the new user to owner, then the first owner can be demoted
	// by the second owner, but the remaining last owner is protected.
	if rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo/users/"+created.ID, owner.AccessToken, `{"role":"owner"}`); rec.Code != http.StatusOK {
		t.Fatalf("promote user status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body, _ = json.Marshal(map[string]string{"email": "new@demo.mypos.local", "password": "new-password"})
	loginRec := request(handler, http.MethodPost, "/api/v1/auth/login", "", string(body))
	var secondOwner sessionPayload
	if err := json.Unmarshal(loginRec.Body.Bytes(), &secondOwner); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo/users/usr_owner", secondOwner.AccessToken, `{"role":"cashier"}`); rec.Code != http.StatusOK {
		t.Fatalf("demote first owner status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodDelete, "/api/v1/websites/web_demo/users/"+created.ID, owner.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("demoted owner remove status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodPatch, "/api/v1/websites/web_demo/users/"+created.ID, secondOwner.AccessToken, `{"active":false}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("self deactivate status = %d, want 422", rec.Code)
	}
}

func TestPaymentMethodsAndProfilePassword(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/payment-methods", owner.AccessToken, `{"name":"QRIS","kind":"qris"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create payment method status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/payment-methods", owner.AccessToken, `{"name":"QRIS","kind":"qris"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate payment method status = %d, want 409", rec.Code)
	}

	otherSession := login(t, handler, "owner@demo.mypos.local")
	rec = request(handler, http.MethodPatch, "/api/v1/me", owner.AccessToken, `{"name":"Owner Renamed","locale":"id"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update profile status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(handler, http.MethodPost, "/api/v1/me/password", owner.AccessToken, `{"current_password":"dummy-password","new_password":"new-owner-password"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("change password status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/me", otherSession.AccessToken, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("other session after password change status = %d, want 401", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/me", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("current session after password change status = %d, want 200", rec.Code)
	}
}

func TestWebCookieRefreshFlow(t *testing.T) {
	cfg := config.Config{TokenSecret: "test-secret", DummyPassword: "dummy-password", CORSOrigins: []string{"http://localhost:3000"}}
	handler := New(store.NewSeeded(cfg.DummyPassword), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	body, _ := json.Marshal(map[string]string{"email": "owner@demo.mypos.local", "password": "dummy-password"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("X-MyPOS-Client", "web")
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("web login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("CORS origin = %q", got)
	}
	var payload sessionPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.RefreshToken != "" {
		t.Fatal("web login must not expose the refresh token in the body")
	}
	var refreshCookie *http.Cookie
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "mypos_refresh" {
			refreshCookie = cookie
		}
	}
	if refreshCookie == nil || refreshCookie.Value == "" {
		t.Fatal("login did not set the refresh cookie")
	}
	if !refreshCookie.HttpOnly || refreshCookie.Path != "/api/v1/auth" || refreshCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("refresh cookie attributes = %+v", refreshCookie)
	}

	// Cookie refresh without the client header is rejected as CSRF.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.AddCookie(refreshCookie)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cookie refresh without header status = %d, want 403", rec.Code)
	}

	// With the header it rotates and sets a new cookie.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.Header.Set("X-MyPOS-Client", "web")
	req.AddCookie(refreshCookie)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cookie refresh status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rotated := ""
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "mypos_refresh" {
			rotated = cookie.Value
		}
	}
	if rotated == "" || rotated == refreshCookie.Value {
		t.Fatal("cookie refresh did not rotate the cookie")
	}

	// Logout clears the cookie.
	var refreshed sessionPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &refreshed); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+refreshed.AccessToken)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d", rec.Code)
	}
	cleared := false
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "mypos_refresh" && cookie.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("logout did not clear the refresh cookie")
	}
}

func TestCORSPreflightAndDisallowedOrigin(t *testing.T) {
	cfg := config.Config{TokenSecret: "test-secret", CORSOrigins: []string{"http://localhost:3000"}}
	handler := New(store.NewSeeded(""), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatal("preflight must allow credentials for the configured origin")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("disallowed origin must not receive CORS headers")
	}
}

func TestInventoryPurchaseFlow(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/stock", cashier.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier stock status = %d, want 403", rec.Code)
	}

	// Buy 10 dummy products at 6000 minor each, plus 5000 shipping.
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases", owner.AccessToken,
		`{"supplier_id":"sup_demo","number":"PO-001","shipping_minor":5000,"items":[{"item_type":"product","item_id":"prd_demo","quantity_ordered_milli":10000,"unit_cost_minor":6000}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create purchase status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var purchase struct {
		ID         string `json:"id"`
		TotalMinor int64  `json:"total_minor"`
		Items      []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	if purchase.TotalMinor != 65000 {
		t.Fatalf("purchase total = %d, want 65000", purchase.TotalMinor)
	}
	itemID := purchase.Items[0].ID

	// Stock must not move before receiving.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/stock", owner.AccessToken, "")
	var stock struct {
		Data []struct {
			ItemID        string `json:"item_id"`
			QuantityMilli int64  `json:"quantity_milli"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stock); err != nil {
		t.Fatal(err)
	}
	for _, balance := range stock.Data {
		if balance.ItemID == "prd_demo" && balance.QuantityMilli != 0 {
			t.Fatalf("stock before receiving = %d, want 0", balance.QuantityMilli)
		}
	}

	// Receive 4 of 10. Landed unit cost is 6500 after shipping allocation.
	receiveBody := `{"idempotency_key":"recv-1","items":[{"purchase_item_id":"` + itemID + `","quantity_milli":4000,"batch_code":"B1","expires_at":"2027-01-31"}]}`
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken, receiveBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("receive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var receipt struct {
		ReceivedValueMinor int64 `json:"received_value_minor"`
		Purchase           struct {
			Status       string `json:"status"`
			PayableMinor int64  `json:"payable_minor"`
		} `json:"purchase"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.ReceivedValueMinor != 26000 || receipt.Purchase.Status != "partially_received" || receipt.Purchase.PayableMinor != 26000 {
		t.Fatalf("receipt = %+v, want value 26000 partially_received payable 26000", receipt)
	}

	// Replaying the same idempotency key must not add stock twice.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken, receiveBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("replay receive status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Over-receiving is rejected.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"recv-2","items":[{"purchase_item_id":"`+itemID+`","quantity_milli":7000}]}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("over-receive status = %d, want 422", rec.Code)
	}

	// Receive the remaining 6.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"recv-3","items":[{"purchase_item_id":"`+itemID+`","quantity_milli":6000}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("receive rest status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Balance is 10 units, value 65000, movements explain it.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/inventory/summary", owner.AccessToken, "")
	var summary struct {
		TotalValueMinor  int64 `json:"total_value_minor"`
		PendingPurchases int   `json:"pending_purchases"`
		PayableMinor     int64 `json:"payable_minor"`
		ExpiringBatches  []struct {
			BatchCode string `json:"batch_code"`
		} `json:"expiring_batches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.TotalValueMinor != 65000 || summary.PendingPurchases != 0 || summary.PayableMinor != 65000 {
		t.Fatalf("summary = %+v, want value 65000 pending 0 payable 65000", summary)
	}
	if len(summary.ExpiringBatches) != 1 || summary.ExpiringBatches[0].BatchCode != "B1" {
		t.Fatalf("expiring batches = %+v", summary.ExpiringBatches)
	}

	// Pay part, then the rest; overpaying is rejected.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/payments", owner.AccessToken, `{"amount_minor":20000}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("payment status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/payments", owner.AccessToken, `{"amount_minor":999999}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("overpay status = %d, want 422", rec.Code)
	}

	// Journals balance.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/journals", owner.AccessToken, "")
	var journals struct {
		Data []struct {
			Lines []struct {
				DebitMinor  int64 `json:"debit_minor"`
				CreditMinor int64 `json:"credit_minor"`
			} `json:"lines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &journals); err != nil {
		t.Fatal(err)
	}
	if len(journals.Data) != 3 {
		t.Fatalf("journal entries = %d, want 3", len(journals.Data))
	}
	for _, entry := range journals.Data {
		debit, credit := int64(0), int64(0)
		for _, line := range entry.Lines {
			debit += line.DebitMinor
			credit += line.CreditMinor
		}
		if debit != credit || debit == 0 {
			t.Fatalf("journal not balanced: debit %d credit %d", debit, credit)
		}
	}

	// Negative adjustment beyond stock is rejected by default policy.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/stock/adjustments", owner.AccessToken,
		`{"item_type":"product","item_id":"prd_demo","quantity_delta_milli":-20000,"reason":"damage"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("negative adjustment status = %d, want 422", rec.Code)
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/stock/adjustments", owner.AccessToken,
		`{"item_type":"product","item_id":"prd_demo","quantity_delta_milli":-1000,"reason":"damage"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("adjustment status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var movement struct {
		BalanceAfterMilli int64 `json:"balance_after_milli"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &movement); err != nil {
		t.Fatal(err)
	}
	if movement.BalanceAfterMilli != 9000 {
		t.Fatalf("balance after adjustment = %d, want 9000", movement.BalanceAfterMilli)
	}

	// Other website stock stays invisible.
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_other/stock", owner.AccessToken, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("other website stock status = %d, want 404", rec.Code)
	}
}

func TestPOSCheckoutShiftFlow(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")
	warehouse := login(t, handler, "warehouse@demo.mypos.local")

	// Stock up: buy and receive 10 dummy products at 600000 minor.
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases", owner.AccessToken,
		`{"supplier_id":"sup_demo","number":"PO-POS","items":[{"item_type":"product","item_id":"prd_demo","quantity_ordered_milli":10000,"unit_cost_minor":600000}]}`)
	var purchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"pos-recv","items":[{"purchase_item_id":"`+purchase.Items[0].ID+`","quantity_milli":10000}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("receive status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Warehouse cannot run the register.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts", warehouse.AccessToken, `{"opening_cash_minor":0}`); rec.Code != http.StatusForbidden {
		t.Fatalf("warehouse shift status = %d, want 403", rec.Code)
	}

	// Checkout without an open shift is rejected by default settings.
	checkoutBody := `{"idempotency_key":"sale-1","discount_minor":200000,"items":[{"product_id":"prd_demo","quantity_milli":2000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":1800000,"tendered_minor":2000000}]}`
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken, checkoutBody); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("checkout without shift status = %d, want 422", rec.Code)
	}

	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts", cashier.AccessToken, `{"opening_cash_minor":50000}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("open shift status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var shift struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shift); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts", cashier.AccessToken, `{"opening_cash_minor":0}`); rec.Code != http.StatusConflict {
		t.Fatalf("second shift status = %d, want 409", rec.Code)
	}

	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken, checkoutBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("checkout status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var sale struct {
		ID         string `json:"id"`
		Number     string `json:"number"`
		TotalMinor int64  `json:"total_minor"`
		COGSMinor  int64  `json:"cogs_minor"`
		BrandName  string `json:"brand_name"`
		Items      []struct {
			ID string `json:"id"`
		} `json:"items"`
		Payments []struct {
			ChangeMinor int64 `json:"change_minor"`
		} `json:"payments"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &sale); err != nil {
		t.Fatal(err)
	}
	if sale.TotalMinor != 1800000 || sale.COGSMinor != 1200000 || sale.Payments[0].ChangeMinor != 200000 || sale.Number == "" || sale.BrandName == "" {
		t.Fatalf("sale = %+v", sale)
	}

	// Replay must not decrement stock or create a second sale.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken, checkoutBody); rec.Code != http.StatusOK {
		t.Fatalf("replay checkout status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/catalog", cashier.AccessToken, "")
	var catalog struct {
		Data []struct {
			ProductID      string `json:"product_id"`
			AvailableMilli int64  `json:"available_milli"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Data) != 1 || catalog.Data[0].AvailableMilli != 8000 {
		t.Fatalf("catalog after sale = %+v, want 8000 milli available", catalog.Data)
	}

	// Payment mismatch and insufficient stock are rejected.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken,
		`{"idempotency_key":"sale-2","items":[{"product_id":"prd_demo","quantity_milli":1000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":1}]}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("payment mismatch status = %d, want 422", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken,
		`{"idempotency_key":"sale-3","items":[{"product_id":"prd_demo","quantity_milli":99000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":99000000}]}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("insufficient stock status = %d, want 422", rec.Code)
	}

	// Return one unit: refund follows the discounted share, stock returns.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales/"+sale.ID+"/returns", cashier.AccessToken,
		`{"refund_kind":"cash","reason":"customer return","items":[{"sale_item_id":"`+sale.Items[0].ID+`","quantity_milli":1000}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("return status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var saleReturn struct {
		RefundMinor int64 `json:"refund_minor"`
		Sale        struct {
			Status string `json:"status"`
		} `json:"sale"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saleReturn); err != nil {
		t.Fatal(err)
	}
	if saleReturn.RefundMinor != 900000 || saleReturn.Sale.Status != "partially_returned" {
		t.Fatalf("return = %+v, want refund 900000 partially_returned", saleReturn)
	}

	// Cash out, then close: expected = 50000 + 1800000 - 900000 - 10000.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts/"+shift.ID+"/cash-movements", cashier.AccessToken,
		`{"movement_type":"cash_out","amount_minor":10000,"reason":"petty cash"}`); rec.Code != http.StatusCreated {
		t.Fatalf("cash movement status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts/"+shift.ID+"/close", cashier.AccessToken,
		`{"counted_cash_minor":900000}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("close with variance and no note status = %d, want 422", rec.Code)
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts/"+shift.ID+"/close", cashier.AccessToken,
		`{"counted_cash_minor":940000}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("close shift status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var closed struct {
		ExpectedCashMinor int64 `json:"expected_cash_minor"`
		VarianceMinor     int64 `json:"variance_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &closed); err != nil {
		t.Fatal(err)
	}
	if closed.ExpectedCashMinor != 940000 || closed.VarianceMinor != 0 {
		t.Fatalf("closed shift = %+v, want expected 940000 variance 0", closed)
	}

	// Journals balance across purchasing, sale, and return.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/journals?limit=50", owner.AccessToken, "")
	var journals struct {
		Data []struct {
			Lines []struct {
				DebitMinor  int64 `json:"debit_minor"`
				CreditMinor int64 `json:"credit_minor"`
			} `json:"lines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &journals); err != nil {
		t.Fatal(err)
	}
	for _, entry := range journals.Data {
		debit, credit := int64(0), int64(0)
		for _, line := range entry.Lines {
			debit += line.DebitMinor
			credit += line.CreditMinor
		}
		if debit != credit {
			t.Fatalf("journal not balanced: debit %d credit %d", debit, credit)
		}
	}

	// Void is owner-only and restores stock through a reversal.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales/"+sale.ID+"/void", cashier.AccessToken, `{"reason":"mistake"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier void status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales/"+sale.ID+"/void", owner.AccessToken, `{"reason":"mistake"}`); rec.Code != http.StatusOK {
		t.Fatalf("owner void status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/catalog", owner.AccessToken, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if catalog.Data[0].AvailableMilli != 10000 {
		t.Fatalf("catalog after void = %+v, want 10000 milli available", catalog.Data)
	}

	// Sales summary excludes the voided sale.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/sales-summary", owner.AccessToken, "")
	var summary struct {
		SalesCount int `json:"sales_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.SalesCount != 0 {
		t.Fatalf("sales summary count = %d, want 0 after void", summary.SalesCount)
	}
}

func TestRecipeProductionWasteOpnameFlow(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	warehouse := login(t, handler, "warehouse@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	// Stock 100 raw units at 100000 minor each.
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases", owner.AccessToken,
		`{"supplier_id":"sup_demo","number":"PO-RAW","items":[{"item_type":"raw_material","item_id":"raw_demo","quantity_ordered_milli":100000,"unit_cost_minor":100000}]}`)
	var purchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"raw-recv","items":[{"purchase_item_id":"`+purchase.Items[0].ID+`","quantity_milli":100000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("receive raw status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Recipe: 5 raw per batch, yield 10 products, additional cost 50000.
	// Batch cost = 5*100000 + 50000 = 550000, HPP = 55000 per unit.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/recipes", warehouse.AccessToken,
		`{"product_id":"prd_demo","yield_milli":10000,"additional_cost_minor":50000,"activate":true,"items":[{"raw_material_id":"raw_demo","quantity_milli":5000}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create recipe status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var recipe struct {
		ID             string `json:"id"`
		Version        int    `json:"version"`
		Status         string `json:"status"`
		BatchCostMinor int64  `json:"batch_cost_minor"`
		UnitCostMinor  int64  `json:"unit_cost_minor"`
		MarginMinor    int64  `json:"margin_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &recipe); err != nil {
		t.Fatal(err)
	}
	if recipe.BatchCostMinor != 550000 || recipe.UnitCostMinor != 55000 || recipe.MarginMinor != 945000 {
		t.Fatalf("recipe HPP = %+v, want batch 550000 unit 55000 margin 945000", recipe)
	}

	// Cashier cannot manage recipes.
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/recipes", cashier.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier recipes status = %d, want 403", rec.Code)
	}

	// Produce 2 batches: consume 10 raw, planned 20, actual 18, waste 2.
	productionBody := `{"recipe_id":"` + recipe.ID + `","idempotency_key":"prod-1","batches_milli":2000,"actual_yield_milli":18000,"waste_milli":2000}`
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/productions", warehouse.AccessToken, productionBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("production status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var production struct {
		IngredientCostMinor int64 `json:"ingredient_cost_minor"`
		WasteCostMinor      int64 `json:"waste_cost_minor"`
		UnitCostMinor       int64 `json:"unit_cost_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &production); err != nil {
		t.Fatal(err)
	}
	// Total cost 1100000, waste share 2/20 = 110000, unit = 990000/18 = 55000.
	if production.IngredientCostMinor != 1000000 || production.WasteCostMinor != 110000 || production.UnitCostMinor != 55000 {
		t.Fatalf("production = %+v", production)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/productions", warehouse.AccessToken, productionBody); rec.Code != http.StatusOK {
		t.Fatalf("replay production status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Production beyond ingredient stock fails without consuming.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/productions", warehouse.AccessToken,
		`{"recipe_id":"`+recipe.ID+`","idempotency_key":"prod-2","batches_milli":100000,"actual_yield_milli":1000000}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("over-production status = %d, want 422", rec.Code)
	}

	// Standalone waste of 3 products.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/waste", warehouse.AccessToken,
		`{"item_type":"product","item_id":"prd_demo","quantity_milli":3000,"reason":"expired"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("waste status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var waste struct {
		ValueMinor int64 `json:"value_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &waste); err != nil {
		t.Fatal(err)
	}
	if waste.ValueMinor != 165000 {
		t.Fatalf("waste value = %d, want 165000", waste.ValueMinor)
	}

	// Opname: product system 15, raw system 90. Count product 14, raw 90.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/opname", warehouse.AccessToken, `{"note":"monthly"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create opname status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var session struct {
		ID    string `json:"id"`
		Items []struct {
			ID                  string `json:"id"`
			ItemType            string `json:"item_type"`
			SystemQuantityMilli int64  `json:"system_quantity_milli"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	counts := ""
	for _, item := range session.Items {
		counted := item.SystemQuantityMilli
		if item.ItemType == "product" {
			if counted != 15000 {
				t.Fatalf("product system quantity = %d, want 15000", counted)
			}
			counted = 14000
		}
		if counts != "" {
			counts += ","
		}
		counts += `{"opname_item_id":"` + item.ID + `","counted_quantity_milli":` + jsonNumber(counted) + `}`
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/opname/"+session.ID+"/counts", warehouse.AccessToken,
		`{"counts":[`+counts+`]}`); rec.Code != http.StatusOK {
		t.Fatalf("count opname status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/opname/"+session.ID+"/submit", warehouse.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("submit opname status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// Warehouse cannot approve or post; owner can.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/opname/"+session.ID+"/approve", warehouse.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("warehouse approve status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/opname/"+session.ID+"/approve", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("owner approve status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/opname/"+session.ID+"/post", owner.AccessToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("post opname status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var posted struct {
		Status             string `json:"status"`
		VarianceValueMinor int64  `json:"variance_value_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &posted); err != nil {
		t.Fatal(err)
	}
	if posted.Status != "posted" || posted.VarianceValueMinor != -55000 {
		t.Fatalf("posted opname = %+v, want posted variance -55000", posted)
	}

	// Journals balance across production, waste, and opname.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/journals?limit=50", owner.AccessToken, "")
	var journals struct {
		Data []struct {
			Lines []struct {
				DebitMinor  int64 `json:"debit_minor"`
				CreditMinor int64 `json:"credit_minor"`
			} `json:"lines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &journals); err != nil {
		t.Fatal(err)
	}
	for _, entry := range journals.Data {
		debit, credit := int64(0), int64(0)
		for _, line := range entry.Lines {
			debit += line.DebitMinor
			credit += line.CreditMinor
		}
		if debit != credit {
			t.Fatalf("journal not balanced: debit %d credit %d", debit, credit)
		}
	}
}

func jsonNumber(value int64) string {
	return strconv.FormatInt(value, 10)
}

func TestCheckoutDeductsRecipeIngredients(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases", owner.AccessToken,
		`{"supplier_id":"sup_demo","number":"PO-RAW2","items":[{"item_type":"raw_material","item_id":"raw_demo","quantity_ordered_milli":100000,"unit_cost_minor":100000}]}`)
	var purchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"raw-recv2","items":[{"purchase_item_id":"`+purchase.Items[0].ID+`","quantity_milli":100000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("receive raw status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// Made-to-order recipe: 0.5 raw per product, HPP 50000.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/recipes", owner.AccessToken,
		`{"product_id":"prd_demo","yield_milli":1000,"deduct_on_sale":true,"activate":true,"items":[{"raw_material_id":"raw_demo","quantity_milli":500}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("create recipe status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts", cashier.AccessToken, `{"opening_cash_minor":0}`); rec.Code != http.StatusCreated {
		t.Fatalf("open shift status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken,
		`{"idempotency_key":"mto-1","items":[{"product_id":"prd_demo","quantity_milli":2000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":2000000,"tendered_minor":2000000}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("checkout status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var sale struct {
		COGSMinor int64 `json:"cogs_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &sale); err != nil {
		t.Fatal(err)
	}
	if sale.COGSMinor != 100000 {
		t.Fatalf("COGS = %d, want 100000 from recipe HPP", sale.COGSMinor)
	}
	// Raw stock fell by 1 unit, product stock untouched.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/stock", owner.AccessToken, "")
	var stock struct {
		Data []struct {
			ItemType      string `json:"item_type"`
			QuantityMilli int64  `json:"quantity_milli"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stock); err != nil {
		t.Fatal(err)
	}
	for _, balance := range stock.Data {
		if balance.ItemType == "raw_material" && balance.QuantityMilli != 99000 {
			t.Fatalf("raw stock = %d, want 99000", balance.QuantityMilli)
		}
		if balance.ItemType == "product" && balance.QuantityMilli != 0 {
			t.Fatalf("product stock = %d, want 0", balance.QuantityMilli)
		}
	}
}

func TestAccountingReportsFlow(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	// Stock 10 products, then sell 2 cash and 1 on credit.
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases", owner.AccessToken,
		`{"supplier_id":"sup_demo","number":"PO-ACC","items":[{"item_type":"product","item_id":"prd_demo","quantity_ordered_milli":10000,"unit_cost_minor":600000}]}`)
	var purchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"acc-recv","items":[{"purchase_item_id":"`+purchase.Items[0].ID+`","quantity_milli":10000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("receive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// Credit payment method.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/payment-methods", owner.AccessToken,
		`{"name":"Tempo","kind":"credit"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create credit method status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var creditMethod struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &creditMethod); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts", cashier.AccessToken, `{"opening_cash_minor":100000}`); rec.Code != http.StatusCreated {
		t.Fatalf("open shift status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken,
		`{"idempotency_key":"acc-cash","items":[{"product_id":"prd_demo","quantity_milli":2000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":2000000,"tendered_minor":2000000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("cash sale status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sales", cashier.AccessToken,
		`{"idempotency_key":"acc-credit","customer_name":"Budi","due_date":"2027-01-15","items":[{"product_id":"prd_demo","quantity_milli":1000}],"payments":[{"payment_method_id":"`+creditMethod.ID+`","amount_minor":1000000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("credit sale status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Receivable exists; pay it partially, overpay is rejected.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/receivables", owner.AccessToken, "")
	var balances struct {
		Receivables []struct {
			ID             string `json:"id"`
			CustomerName   string `json:"customer_name"`
			RemainingMinor int64  `json:"remaining_minor"`
			Status         string `json:"status"`
		} `json:"receivables"`
		Payables []struct {
			RemainingMinor int64 `json:"remaining_minor"`
		} `json:"payables"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &balances); err != nil {
		t.Fatal(err)
	}
	if len(balances.Receivables) != 1 || balances.Receivables[0].RemainingMinor != 1000000 || balances.Receivables[0].CustomerName != "Budi" {
		t.Fatalf("receivables = %+v", balances.Receivables)
	}
	if len(balances.Payables) != 1 || balances.Payables[0].RemainingMinor != 6000000 {
		t.Fatalf("payables = %+v", balances.Payables)
	}
	receivableID := balances.Receivables[0].ID
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/receivables/"+receivableID+"/payments", owner.AccessToken,
		`{"amount_minor":1500000}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("overpay receivable status = %d, want 422", rec.Code)
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/receivables/"+receivableID+"/payments", owner.AccessToken,
		`{"amount_minor":400000}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("pay receivable status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var paid struct {
		RemainingMinor int64  `json:"remaining_minor"`
		Status         string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &paid); err != nil {
		t.Fatal(err)
	}
	if paid.RemainingMinor != 600000 || paid.Status != "partially_paid" {
		t.Fatalf("paid receivable = %+v", paid)
	}

	// Operating expense and manual journal.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/expenses", owner.AccessToken,
		`{"category":"rent","amount_minor":500000,"note":"monthly rent"}`); rec.Code != http.StatusCreated {
		t.Fatalf("expense status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/journals/manual", owner.AccessToken,
		`{"memo":"owner capital","lines":[{"account_code":"1100","debit_minor":5000000},{"account_code":"3100","credit_minor":5000000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("manual journal status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/journals/manual", owner.AccessToken,
		`{"memo":"unbalanced","lines":[{"account_code":"1100","debit_minor":100},{"account_code":"3100","credit_minor":99}]}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unbalanced journal status = %d, want 422", rec.Code)
	}

	// Reports reconcile: revenue 3000000, COGS 1800000, rent 500000,
	// net profit 700000. Cash: 2000000 sale + 400000 receivable
	// + 5000000 capital - 500000 rent = 6900000.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/reports/sales", owner.AccessToken, "")
	var salesReport struct {
		Transactions     int   `json:"transactions"`
		NetRevenueMinor  int64 `json:"net_revenue_minor"`
		COGSMinor        int64 `json:"cogs_minor"`
		GrossProfitMinor int64 `json:"gross_profit_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &salesReport); err != nil {
		t.Fatal(err)
	}
	if salesReport.Transactions != 2 || salesReport.NetRevenueMinor != 3000000 ||
		salesReport.COGSMinor != 1800000 || salesReport.GrossProfitMinor != 1200000 {
		t.Fatalf("sales report = %+v", salesReport)
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/reports/profit-loss", owner.AccessToken, "")
	var profitLoss struct {
		RevenueMinor          int64 `json:"revenue_minor"`
		OperatingExpenseMinor int64 `json:"operating_expense_minor"`
		NetProfitMinor        int64 `json:"net_profit_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &profitLoss); err != nil {
		t.Fatal(err)
	}
	if profitLoss.RevenueMinor != 3000000 || profitLoss.OperatingExpenseMinor != 500000 || profitLoss.NetProfitMinor != 700000 {
		t.Fatalf("profit loss = %+v", profitLoss)
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/reports/cash-flow", owner.AccessToken, "")
	var cashFlow struct {
		ClosingMinor int64 `json:"closing_minor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cashFlow); err != nil {
		t.Fatal(err)
	}
	if cashFlow.ClosingMinor != 6900000 {
		t.Fatalf("cash closing = %d, want 6900000", cashFlow.ClosingMinor)
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/reports/chart-of-accounts", owner.AccessToken, "")
	var chart struct {
		Balanced bool `json:"balanced"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &chart); err != nil {
		t.Fatal(err)
	}
	if !chart.Balanced {
		t.Fatal("trial balance is not balanced")
	}
	// Cashier cannot see owner reports.
	if rec := request(handler, http.MethodGet, "/api/v1/websites/web_demo/reports/profit-loss", cashier.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("cashier profit-loss status = %d, want 403", rec.Code)
	}
	// CSV export carries the same backend numbers.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/reports/sales.csv", owner.AccessToken, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "net_revenue,3000000") {
		t.Fatalf("csv status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Closing the current period blocks manual journals and expenses
	// dated inside it; reopening restores posting.
	period := time.Now().UTC().Format("2006-01")
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/periods/close", owner.AccessToken,
		`{"period":"`+period+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("close period status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/expenses", owner.AccessToken,
		`{"category":"other","amount_minor":1000}`); rec.Code != http.StatusConflict {
		t.Fatalf("expense in closed period status = %d, want 409", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/periods/reopen", owner.AccessToken,
		`{"period":"`+period+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("reopen period status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/expenses", owner.AccessToken,
		`{"category":"other","amount_minor":1000}`); rec.Code != http.StatusCreated {
		t.Fatalf("expense after reopen status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestOfflineSyncFlow(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	cashier := login(t, handler, "cashier@demo.mypos.local")

	// Stock 5 products and open a cashier shift.
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases", owner.AccessToken,
		`{"supplier_id":"sup_demo","number":"PO-SYNC","items":[{"item_type":"product","item_id":"prd_demo","quantity_ordered_milli":5000,"unit_cost_minor":600000}]}`)
	var purchase struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/purchases/"+purchase.ID+"/receive", owner.AccessToken,
		`{"idempotency_key":"sync-recv","items":[{"purchase_item_id":"`+purchase.Items[0].ID+`","quantity_milli":5000}]}`); rec.Code != http.StatusCreated {
		t.Fatalf("receive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/shifts", cashier.AccessToken, `{"opening_cash_minor":0}`); rec.Code != http.StatusCreated {
		t.Fatalf("open shift status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Register the cashier tablet.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/devices", cashier.AccessToken,
		`{"name":"Tablet kasir","platform":"android","client_device_id":"tablet-1"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register device status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var device struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &device); err != nil {
		t.Fatal(err)
	}

	batch := `{"device_id":"` + device.ID + `","operations":[
		{"client_operation_id":"op-1","type":"sale_checkout","payload":{"items":[{"product_id":"prd_demo","quantity_milli":2000,"expected_unit_price_minor":1000000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":2000000,"tendered_minor":2000000}]}},
		{"client_operation_id":"op-2","type":"sale_checkout","payload":{"items":[{"product_id":"prd_demo","quantity_milli":1000,"expected_unit_price_minor":900000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":900000,"tendered_minor":900000}]}},
		{"client_operation_id":"op-3","type":"sale_checkout","payload":{"items":[{"product_id":"prd_demo","quantity_milli":9000}],"payments":[{"payment_method_id":"pay_cash_demo","amount_minor":9000000,"tendered_minor":9000000}]}}
	]}`
	type syncResult struct {
		Data []struct {
			ID                string `json:"id"`
			ClientOperationID string `json:"client_operation_id"`
			Status            string `json:"status"`
			Reason            string `json:"reason"`
			ResultID          string `json:"result_id"`
		} `json:"data"`
	}
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/sync/batch", cashier.AccessToken, batch)
	if rec.Code != http.StatusOK {
		t.Fatalf("sync batch status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var first syncResult
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Data) != 3 || first.Data[0].Status != "accepted" || first.Data[0].ResultID == "" {
		t.Fatalf("first sync = %+v", first.Data)
	}
	if first.Data[1].Status != "conflict" || first.Data[1].Reason != "price_changed" {
		t.Fatalf("price conflict = %+v", first.Data[1])
	}
	if first.Data[2].Status != "conflict" || first.Data[2].Reason != "insufficient_stock" {
		t.Fatalf("stock conflict = %+v", first.Data[2])
	}

	// Replaying the whole batch returns the same outcomes and does not
	// sell twice: catalog stock stays at 3000 milli.
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/sync/batch", cashier.AccessToken, batch)
	var replay syncResult
	if err := json.Unmarshal(rec.Body.Bytes(), &replay); err != nil {
		t.Fatal(err)
	}
	if replay.Data[0].ResultID != first.Data[0].ResultID {
		t.Fatalf("replay created a second sale: %+v vs %+v", replay.Data[0], first.Data[0])
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/catalog", cashier.AccessToken, "")
	var catalog struct {
		Data []struct {
			AvailableMilli int64 `json:"available_milli"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Data) != 1 || catalog.Data[0].AvailableMilli != 3000 {
		t.Fatalf("catalog after sync = %+v", catalog.Data)
	}

	// Resolve the price conflict by retrying at the current price: the
	// payment no longer covers the total, so it stays a conflict; then
	// discard it. Discard the stock conflict too.
	priceOp := first.Data[1].ID
	rec = request(handler, http.MethodPost, "/api/v1/websites/web_demo/sync/operations/"+priceOp+"/resolve", owner.AccessToken, `{"action":"retry"}`)
	var resolved struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resolved); err != nil {
		t.Fatal(err)
	}
	if resolved.Status != "conflict" {
		t.Fatalf("retry with stale payment = %+v", resolved)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sync/operations/"+priceOp+"/resolve", owner.AccessToken, `{"action":"discard"}`); rec.Code != http.StatusOK {
		t.Fatalf("discard status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sync/operations/"+first.Data[2].ID+"/resolve", owner.AccessToken, `{"action":"discard"}`); rec.Code != http.StatusOK {
		t.Fatalf("discard stock conflict status = %d", rec.Code)
	}

	// Status counts and device revocation.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/sync/status", owner.AccessToken, "")
	var status struct {
		Counts map[string]int `json:"counts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Counts["accepted"] != 1 || status.Counts["discarded"] != 2 || status.Counts["conflict"] != 0 {
		t.Fatalf("sync counts = %+v", status.Counts)
	}
	if rec := request(handler, http.MethodDelete, "/api/v1/websites/web_demo/devices/"+device.ID, owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("revoke device status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/sync/batch", cashier.AccessToken, batch); rec.Code != http.StatusForbidden {
		t.Fatalf("sync from revoked device status = %d, want 403", rec.Code)
	}
}

func TestMultiWebsiteFlow(t *testing.T) {
	handler := testHandler()
	owner := login(t, handler, "owner@demo.mypos.local")
	other := login(t, handler, "other@demo.mypos.local")

	// Duplicate the demo website with master data. Configuration and
	// products copy; stock, sales, and users do not.
	rec := request(handler, http.MethodPost, "/api/v1/websites/web_demo/duplicate", owner.AccessToken,
		`{"name":"Second Store","slug":"second-store","copy_master_data":true}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicate status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var duplicated struct {
		Website struct {
			ID string `json:"id"`
		} `json:"website"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &duplicated); err != nil {
		t.Fatal(err)
	}
	newID := duplicated.Website.ID
	rec = request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/products", owner.AccessToken, "")
	var products struct {
		Data []struct {
			SKU string `json:"sku"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &products); err != nil {
		t.Fatal(err)
	}
	if len(products.Data) != 1 || products.Data[0].SKU != "DEMO-001" {
		t.Fatalf("copied products = %+v", products.Data)
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/stock", owner.AccessToken, "")
	var stock struct {
		Data []struct {
			QuantityMilli int64 `json:"quantity_milli"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stock); err != nil {
		t.Fatal(err)
	}
	for _, balance := range stock.Data {
		if balance.QuantityMilli != 0 {
			t.Fatalf("duplicated website inherited stock: %+v", stock.Data)
		}
	}
	rec = request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/users", owner.AccessToken, "")
	var users struct {
		Data []struct {
			Email string `json:"email"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &users); err != nil {
		t.Fatal(err)
	}
	if len(users.Data) != 1 || users.Data[0].Email != "owner@demo.mypos.local" {
		t.Fatalf("duplicated users = %+v", users.Data)
	}
	// The other tenant cannot touch the new website.
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/products", other.AccessToken, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant status = %d, want 404", rec.Code)
	}

	// Export configuration and import it into the duplicate after
	// changing the source brand; operational data is untouched.
	rec = request(handler, http.MethodGet, "/api/v1/websites/web_demo/config-export", owner.AccessToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("export status = %d, body = %s", rec.Code, rec.Body.String())
	}
	exported := rec.Body.String()
	if strings.Contains(exported, "sale") && strings.Contains(exported, "total_minor") {
		t.Fatal("config export leaks operational data")
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+newID+"/config-import", owner.AccessToken, exported); rec.Code != http.StatusOK {
		t.Fatalf("import status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+newID+"/config-import", owner.AccessToken, `{"version":99}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid import status = %d, want 422", rec.Code)
	}

	// Consolidated report covers only websites the owner owns: demo and
	// the duplicate, not the other tenant.
	rec = request(handler, http.MethodGet, "/api/v1/reports/consolidated", owner.AccessToken, "")
	var consolidated struct {
		Websites []struct {
			Slug string `json:"slug"`
		} `json:"websites"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &consolidated); err != nil {
		t.Fatal(err)
	}
	if len(consolidated.Websites) != 2 {
		t.Fatalf("consolidated websites = %+v", consolidated.Websites)
	}
	for _, website := range consolidated.Websites {
		if website.Slug == "other-demo" {
			t.Fatal("consolidated report includes another tenant")
		}
	}

	// Archive blocks operations; export and unarchive stay reachable.
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+newID+"/archive", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("archive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/products", owner.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("archived products status = %d, want 403", rec.Code)
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/config-export", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("archived export status = %d, want 200", rec.Code)
	}
	if rec := request(handler, http.MethodPost, "/api/v1/websites/"+newID+"/unarchive", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("unarchive status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/products", owner.AccessToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("unarchived products status = %d, want 200", rec.Code)
	}

	// Audit logs record the lifecycle actions per website.
	rec = request(handler, http.MethodGet, "/api/v1/websites/"+newID+"/audit-logs", owner.AccessToken, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "website.duplicate") {
		t.Fatalf("audit logs status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
