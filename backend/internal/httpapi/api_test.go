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
