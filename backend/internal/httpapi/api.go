package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/config"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/store"
)

type contextKey string

const (
	userKey      contextKey = "user"
	requestIDKey contextKey = "request_id"
)

type API struct {
	store  *store.Store
	cfg    config.Config
	logger *slog.Logger
}

func New(st *store.Store, cfg config.Config, logger *slog.Logger) http.Handler {
	api := &API{store: st, cfg: cfg, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", api.health)
	mux.HandleFunc("GET /api/v1/health", api.health)
	mux.HandleFunc("GET /api/v1/brand-presets", api.brandPresets)
	mux.HandleFunc("POST /api/v1/auth/login", api.login)
	mux.Handle("GET /api/v1/me", api.auth(http.HandlerFunc(api.me)))
	mux.Handle("GET /api/v1/websites", api.auth(http.HandlerFunc(api.websites)))
	mux.Handle("GET /api/v1/websites/{website_id}/brand", api.auth(http.HandlerFunc(api.brand)))
	mux.Handle("GET /api/v1/websites/{website_id}/categories", api.auth(http.HandlerFunc(api.listCategories)))
	mux.Handle("POST /api/v1/websites/{website_id}/categories", api.auth(http.HandlerFunc(api.createCategory)))
	mux.Handle("GET /api/v1/websites/{website_id}/units", api.auth(http.HandlerFunc(api.listUnits)))
	mux.Handle("POST /api/v1/websites/{website_id}/units", api.auth(http.HandlerFunc(api.createUnit)))
	mux.Handle("GET /api/v1/websites/{website_id}/suppliers", api.auth(http.HandlerFunc(api.listSuppliers)))
	mux.Handle("POST /api/v1/websites/{website_id}/suppliers", api.auth(http.HandlerFunc(api.createSupplier)))
	mux.Handle("GET /api/v1/websites/{website_id}/products", api.auth(http.HandlerFunc(api.listProducts)))
	mux.Handle("POST /api/v1/websites/{website_id}/products", api.auth(http.HandlerFunc(api.createProduct)))
	mux.Handle("GET /api/v1/websites/{website_id}/raw-materials", api.auth(http.HandlerFunc(api.listRawMaterials)))
	mux.Handle("POST /api/v1/websites/{website_id}/raw-materials", api.auth(http.HandlerFunc(api.createRawMaterial)))
	return api.requestID(mux)
}

func (a *API) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			buf := make([]byte, 8)
			_, _ = rand.Read(buf)
			id = hex.EncodeToString(buf)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "mypos-api", "version": "v1"})
}

func (a *API) brandPresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": domain.BrandPresets()})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if a.cfg.TokenSecret == "" || a.cfg.DummyPassword == "" {
		a.writeError(w, r, http.StatusServiceUnavailable, "auth_not_configured", "Authentication is not configured")
		return
	}
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, r, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	user, ok := a.store.UserByEmail(strings.TrimSpace(strings.ToLower(req.Email)))
	if !ok || !hmac.Equal([]byte(req.Password), []byte(a.cfg.DummyPassword)) {
		a.writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect")
		return
	}
	token, expiresAt := a.issueToken(user.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_at":   expiresAt.Format(time.RFC3339),
		"user":         user,
		"websites":     a.store.WebsitesForUser(user.ID),
	})
}

func (a *API) issueToken(userID string) (string, time.Time) {
	expiresAt := time.Now().UTC().Add(12 * time.Hour)
	payload := userID + "." + strconv.FormatInt(expiresAt.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(a.cfg.TokenSecret))
	mac.Write([]byte(payload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + signature, expiresAt
}

func (a *API) parseToken(token string) (string, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || a.cfg.TokenSecret == "" {
		return "", false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(a.cfg.TokenSecret))
	mac.Write(payloadBytes)
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return "", false
	}
	fields := strings.Split(string(payloadBytes), ".")
	if len(fields) != 2 {
		return "", false
	}
	expiresUnix, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().UTC().Unix() > expiresUnix {
		return "", false
	}
	return fields[0], true
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token, found := strings.CutPrefix(header, "Bearer ")
		if !found {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		userID, ok := a.parseToken(token)
		if !ok {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		user, ok := a.store.UserByID(userID)
		if !ok {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, user)))
	})
}

func currentUser(r *http.Request) domain.User {
	user, _ := r.Context().Value(userKey).(domain.User)
	return user
}

// requireMembership is the tenant gate. A website the user does not belong
// to is reported as not found so its existence is not leaked.
func (a *API) requireMembership(w http.ResponseWriter, r *http.Request) (domain.Membership, bool) {
	websiteID := r.PathValue("website_id")
	membership, ok := a.store.Membership(websiteID, currentUser(r).ID)
	if !ok {
		a.writeError(w, r, http.StatusNotFound, "website_not_found", "Website was not found")
		return domain.Membership{}, false
	}
	return membership, true
}

func (a *API) requireMasterDataManager(w http.ResponseWriter, r *http.Request) (domain.Membership, bool) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return membership, false
	}
	if !membership.Role.CanManageMasterData() {
		a.writeError(w, r, http.StatusForbidden, "forbidden", "This role cannot manage master data")
		return membership, false
	}
	return membership, true
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	writeJSON(w, http.StatusOK, map[string]any{"user": user, "websites": a.store.WebsitesForUser(user.ID)})
}

func (a *API) websites(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": a.store.WebsitesForUser(currentUser(r).ID)})
}

func (a *API) brand(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	brand, ok := a.store.Brand(r.PathValue("website_id"))
	if !ok {
		a.writeError(w, r, http.StatusNotFound, "brand_not_found", "Brand was not found")
		return
	}
	writeJSON(w, http.StatusOK, brand)
}

func paginate[T any](r *http.Request, items []T) ([]T, int, int) {
	limit := 50
	offset := 0
	if value, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && value > 0 && value <= 200 {
		limit = value
	}
	if value, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && value >= 0 {
		offset = value
	}
	if offset > len(items) {
		return []T{}, limit, offset
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], limit, offset
}

func writeList[T any](w http.ResponseWriter, r *http.Request, items []T) {
	if items == nil {
		items = []T{}
	}
	page, limit, offset := paginate(r, items)
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       page,
		"pagination": map[string]any{"limit": limit, "offset": offset, "total": len(items)},
	})
}

func decode[T any](a *API, w http.ResponseWriter, r *http.Request) (T, bool) {
	var value T
	if err := json.NewDecoder(r.Body).Decode(&value); err != nil {
		a.writeError(w, r, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return value, false
	}
	return value, true
}

func (a *API) listCategories(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	writeList(w, r, a.store.Categories(r.PathValue("website_id")))
}

func (a *API) createCategory(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMasterDataManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name string `json:"name"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name is required")
		return
	}
	writeJSON(w, http.StatusCreated, a.store.AddCategory(membership.WebsiteID, strings.TrimSpace(req.Name)))
}

func (a *API) listUnits(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	writeList(w, r, a.store.Units(r.PathValue("website_id")))
}

func (a *API) createUnit(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMasterDataManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Symbol) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name and symbol are required")
		return
	}
	writeJSON(w, http.StatusCreated, a.store.AddUnit(membership.WebsiteID, strings.TrimSpace(req.Name), strings.TrimSpace(req.Symbol)))
}

func (a *API) listSuppliers(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	writeList(w, r, a.store.Suppliers(r.PathValue("website_id")))
}

func (a *API) createSupplier(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMasterDataManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
		Email string `json:"email"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name is required")
		return
	}
	writeJSON(w, http.StatusCreated, a.store.AddSupplier(membership.WebsiteID, strings.TrimSpace(req.Name), req.Phone, req.Email))
}

func (a *API) listProducts(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	writeList(w, r, a.store.Products(r.PathValue("website_id")))
}

func (a *API) createProduct(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMasterDataManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[domain.Product](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SKU) == "" || req.PriceMinor < 0 || req.CostMinor < 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name, SKU, and non-negative prices are required")
		return
	}
	if req.Kind == "" {
		req.Kind = "finished"
	}
	if req.Kind != "finished" && req.Kind != "processed" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Kind must be finished or processed")
		return
	}
	req.WebsiteID = membership.WebsiteID
	writeJSON(w, http.StatusCreated, a.store.AddProduct(req))
}

func (a *API) listRawMaterials(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	if !membership.Role.CanManageMasterData() {
		a.writeError(w, r, http.StatusForbidden, "forbidden", "This role cannot view raw materials")
		return
	}
	writeList(w, r, a.store.RawMaterials(r.PathValue("website_id")))
}

func (a *API) createRawMaterial(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMasterDataManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[domain.RawMaterial](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SKU) == "" || req.CostMinor < 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name, SKU, and a non-negative cost are required")
		return
	}
	req.WebsiteID = membership.WebsiteID
	writeJSON(w, http.StatusCreated, a.store.AddRawMaterial(req))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *API) writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	requestID, _ := r.Context().Value(requestIDKey).(string)
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": message, "request_id": requestID},
	})
}
