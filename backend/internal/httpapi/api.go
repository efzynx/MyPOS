package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/config"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const (
	userKey      contextKey = "user"
	sessionKey   contextKey = "session"
	requestIDKey contextKey = "request_id"
)

type API struct {
	repo   repository.Repository
	cfg    config.Config
	logger *slog.Logger
	logins *loginLimiter
}

func New(repo repository.Repository, cfg config.Config, logger *slog.Logger) http.Handler {
	if cfg.AccessTokenTTL <= 0 {
		cfg.AccessTokenTTL = 15 * time.Minute
	}
	if cfg.RefreshTokenTTL <= 0 {
		cfg.RefreshTokenTTL = 30 * 24 * time.Hour
	}
	api := &API{repo: repo, cfg: cfg, logger: logger, logins: newLoginLimiter()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", api.health)
	mux.HandleFunc("GET /api/v1/health", api.health)
	mux.HandleFunc("GET /api/v1/brand-presets", api.brandPresets)
	mux.HandleFunc("POST /api/v1/auth/login", api.login)
	mux.HandleFunc("POST /api/v1/auth/refresh", api.refresh)
	mux.Handle("POST /api/v1/auth/logout", api.auth(http.HandlerFunc(api.logout)))
	mux.Handle("GET /api/v1/auth/sessions", api.auth(http.HandlerFunc(api.sessions)))
	mux.Handle("DELETE /api/v1/auth/sessions/{session_id}", api.auth(http.HandlerFunc(api.revokeSession)))
	mux.Handle("GET /api/v1/me", api.auth(http.HandlerFunc(api.me)))
	mux.Handle("GET /api/v1/websites", api.auth(http.HandlerFunc(api.websites)))
	mux.Handle("GET /api/v1/websites/{website_id}/brand", api.auth(http.HandlerFunc(api.brand)))
	mux.Handle("POST /api/v1/websites", api.auth(http.HandlerFunc(api.createWebsite)))
	mux.Handle("GET /api/v1/websites/{website_id}", api.auth(http.HandlerFunc(api.getWebsite)))
	mux.Handle("PATCH /api/v1/websites/{website_id}", api.auth(http.HandlerFunc(api.updateWebsite)))
	mux.Handle("PUT /api/v1/websites/{website_id}/brand", api.auth(http.HandlerFunc(api.updateBrand)))
	mux.Handle("GET /api/v1/websites/{website_id}/settings", api.auth(http.HandlerFunc(api.getSettings)))
	mux.Handle("PATCH /api/v1/websites/{website_id}/settings", api.auth(http.HandlerFunc(api.updateSettings)))
	mux.Handle("GET /api/v1/websites/{website_id}/users", api.auth(http.HandlerFunc(api.listWebsiteUsers)))
	mux.Handle("POST /api/v1/websites/{website_id}/users", api.auth(http.HandlerFunc(api.createWebsiteUser)))
	mux.Handle("PATCH /api/v1/websites/{website_id}/users/{user_id}", api.auth(http.HandlerFunc(api.updateWebsiteUser)))
	mux.Handle("DELETE /api/v1/websites/{website_id}/users/{user_id}", api.auth(http.HandlerFunc(api.removeWebsiteUser)))
	mux.Handle("POST /api/v1/websites/{website_id}/users/{user_id}/revoke-sessions", api.auth(http.HandlerFunc(api.revokeWebsiteUserSessions)))
	mux.Handle("GET /api/v1/websites/{website_id}/payment-methods", api.auth(http.HandlerFunc(api.listPaymentMethods)))
	mux.Handle("POST /api/v1/websites/{website_id}/payment-methods", api.auth(http.HandlerFunc(api.createPaymentMethod)))
	mux.Handle("PATCH /api/v1/websites/{website_id}/payment-methods/{method_id}", api.auth(http.HandlerFunc(api.updatePaymentMethod)))
	mux.Handle("PATCH /api/v1/me", api.auth(http.HandlerFunc(api.updateProfile)))
	mux.Handle("POST /api/v1/me/password", api.auth(http.HandlerFunc(api.changePassword)))
	mux.Handle("POST /api/v1/websites/{website_id}/recipes", api.auth(http.HandlerFunc(api.createRecipe)))
	mux.Handle("GET /api/v1/websites/{website_id}/recipes", api.auth(http.HandlerFunc(api.listRecipes)))
	mux.Handle("POST /api/v1/websites/{website_id}/recipes/{recipe_id}/activate", api.auth(http.HandlerFunc(api.activateRecipe)))
	mux.Handle("POST /api/v1/websites/{website_id}/productions", api.auth(http.HandlerFunc(api.runProduction)))
	mux.Handle("GET /api/v1/websites/{website_id}/productions", api.auth(http.HandlerFunc(api.listProductions)))
	mux.Handle("POST /api/v1/websites/{website_id}/waste", api.auth(http.HandlerFunc(api.recordWaste)))
	mux.Handle("GET /api/v1/websites/{website_id}/waste", api.auth(http.HandlerFunc(api.listWaste)))
	mux.Handle("POST /api/v1/websites/{website_id}/opname", api.auth(http.HandlerFunc(api.createOpname)))
	mux.Handle("GET /api/v1/websites/{website_id}/opname", api.auth(http.HandlerFunc(api.listOpname)))
	mux.Handle("GET /api/v1/websites/{website_id}/opname/{session_id}", api.auth(http.HandlerFunc(api.getOpname)))
	mux.Handle("POST /api/v1/websites/{website_id}/opname/{session_id}/counts", api.auth(http.HandlerFunc(api.countOpname)))
	mux.Handle("POST /api/v1/websites/{website_id}/opname/{session_id}/submit", api.auth(api.transitionOpname("submit")))
	mux.Handle("POST /api/v1/websites/{website_id}/opname/{session_id}/approve", api.auth(api.transitionOpname("approve")))
	mux.Handle("POST /api/v1/websites/{website_id}/opname/{session_id}/post", api.auth(api.transitionOpname("post")))
	mux.Handle("POST /api/v1/websites/{website_id}/opname/{session_id}/cancel", api.auth(api.transitionOpname("cancel")))
	mux.Handle("GET /api/v1/websites/{website_id}/reports/sales", api.auth(http.HandlerFunc(api.salesReport)))
	mux.Handle("GET /api/v1/websites/{website_id}/reports/sales.csv", api.auth(http.HandlerFunc(api.salesReportCSV)))
	mux.Handle("GET /api/v1/websites/{website_id}/reports/profit-loss", api.auth(http.HandlerFunc(api.profitLoss)))
	mux.Handle("GET /api/v1/websites/{website_id}/reports/cash-flow", api.auth(http.HandlerFunc(api.cashFlow)))
	mux.Handle("GET /api/v1/websites/{website_id}/reports/chart-of-accounts", api.auth(http.HandlerFunc(api.chartOfAccounts)))
	mux.Handle("GET /api/v1/websites/{website_id}/reports/owner-dashboard", api.auth(http.HandlerFunc(api.ownerDashboard)))
	mux.Handle("POST /api/v1/websites/{website_id}/journals/manual", api.auth(http.HandlerFunc(api.createManualJournal)))
	mux.Handle("POST /api/v1/websites/{website_id}/expenses", api.auth(http.HandlerFunc(api.recordExpense)))
	mux.Handle("GET /api/v1/websites/{website_id}/expenses", api.auth(http.HandlerFunc(api.listExpenses)))
	mux.Handle("GET /api/v1/websites/{website_id}/receivables", api.auth(http.HandlerFunc(api.listReceivables)))
	mux.Handle("POST /api/v1/websites/{website_id}/receivables/{receivable_id}/payments", api.auth(http.HandlerFunc(api.payReceivable)))
	mux.Handle("POST /api/v1/websites/{website_id}/periods/close", api.auth(http.HandlerFunc(api.closePeriod)))
	mux.Handle("POST /api/v1/websites/{website_id}/periods/reopen", api.auth(http.HandlerFunc(api.reopenPeriod)))
	mux.Handle("GET /api/v1/websites/{website_id}/periods", api.auth(http.HandlerFunc(api.listPeriodCloses)))
	mux.Handle("POST /api/v1/websites/{website_id}/devices", api.auth(http.HandlerFunc(api.registerDevice)))
	mux.Handle("GET /api/v1/websites/{website_id}/devices", api.auth(http.HandlerFunc(api.listDevices)))
	mux.Handle("DELETE /api/v1/websites/{website_id}/devices/{device_id}", api.auth(http.HandlerFunc(api.revokeDevice)))
	mux.Handle("POST /api/v1/websites/{website_id}/sync/batch", api.auth(http.HandlerFunc(api.syncBatch)))
	mux.Handle("GET /api/v1/websites/{website_id}/sync/status", api.auth(http.HandlerFunc(api.syncStatus)))
	mux.Handle("POST /api/v1/websites/{website_id}/sync/operations/{operation_id}/resolve", api.auth(http.HandlerFunc(api.resolveSyncOperation)))
	mux.Handle("POST /api/v1/websites/{website_id}/duplicate", api.auth(http.HandlerFunc(api.duplicateWebsite)))
	mux.Handle("GET /api/v1/websites/{website_id}/config-export", api.auth(http.HandlerFunc(api.exportConfig)))
	mux.Handle("POST /api/v1/websites/{website_id}/config-import", api.auth(http.HandlerFunc(api.importConfig)))
	mux.Handle("POST /api/v1/websites/{website_id}/archive", api.auth(http.HandlerFunc(api.archiveWebsite)))
	mux.Handle("POST /api/v1/websites/{website_id}/unarchive", api.auth(http.HandlerFunc(api.unarchiveWebsite)))
	mux.Handle("GET /api/v1/websites/{website_id}/audit-logs", api.auth(http.HandlerFunc(api.auditLogs)))
	mux.Handle("GET /api/v1/reports/consolidated", api.auth(http.HandlerFunc(api.consolidatedReport)))
	mux.Handle("GET /api/v1/websites/{website_id}/catalog", api.auth(http.HandlerFunc(api.listCatalog)))
	mux.Handle("POST /api/v1/websites/{website_id}/shifts", api.auth(http.HandlerFunc(api.openShift)))
	mux.Handle("GET /api/v1/websites/{website_id}/shifts/current", api.auth(http.HandlerFunc(api.currentShift)))
	mux.Handle("GET /api/v1/websites/{website_id}/shifts", api.auth(http.HandlerFunc(api.listShifts)))
	mux.Handle("POST /api/v1/websites/{website_id}/shifts/{shift_id}/cash-movements", api.auth(http.HandlerFunc(api.shiftCashMovement)))
	mux.Handle("POST /api/v1/websites/{website_id}/shifts/{shift_id}/close", api.auth(http.HandlerFunc(api.closeShift)))
	mux.Handle("POST /api/v1/websites/{website_id}/sales", api.auth(http.HandlerFunc(api.checkout)))
	mux.Handle("GET /api/v1/websites/{website_id}/sales", api.auth(http.HandlerFunc(api.listSales)))
	mux.Handle("GET /api/v1/websites/{website_id}/sales/{sale_id}", api.auth(http.HandlerFunc(api.getSale)))
	mux.Handle("POST /api/v1/websites/{website_id}/sales/{sale_id}/void", api.auth(http.HandlerFunc(api.voidSale)))
	mux.Handle("POST /api/v1/websites/{website_id}/sales/{sale_id}/returns", api.auth(http.HandlerFunc(api.returnSale)))
	mux.Handle("GET /api/v1/websites/{website_id}/sales-summary", api.auth(http.HandlerFunc(api.salesSummary)))
	mux.Handle("GET /api/v1/websites/{website_id}/stock", api.auth(http.HandlerFunc(api.listStock)))
	mux.Handle("GET /api/v1/websites/{website_id}/stock/movements", api.auth(http.HandlerFunc(api.listStockMovements)))
	mux.Handle("POST /api/v1/websites/{website_id}/stock/adjustments", api.auth(http.HandlerFunc(api.adjustStock)))
	mux.Handle("GET /api/v1/websites/{website_id}/inventory/summary", api.auth(http.HandlerFunc(api.inventorySummary)))
	mux.Handle("GET /api/v1/websites/{website_id}/purchases", api.auth(http.HandlerFunc(api.listPurchases)))
	mux.Handle("POST /api/v1/websites/{website_id}/purchases", api.auth(http.HandlerFunc(api.createPurchase)))
	mux.Handle("GET /api/v1/websites/{website_id}/purchases/{purchase_id}", api.auth(http.HandlerFunc(api.getPurchase)))
	mux.Handle("POST /api/v1/websites/{website_id}/purchases/{purchase_id}/receive", api.auth(http.HandlerFunc(api.receivePurchase)))
	mux.Handle("POST /api/v1/websites/{website_id}/purchases/{purchase_id}/payments", api.auth(http.HandlerFunc(api.recordPurchasePayment)))
	mux.Handle("GET /api/v1/websites/{website_id}/journals", api.auth(http.HandlerFunc(api.listJournals)))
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
	return api.cors(api.requestID(mux))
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

const refreshCookieName = "mypos_refresh"

// cors allows the separate web client to call the API with credentials.
// Only configured origins are reflected, never a wildcard, because the
// refresh cookie must not be usable from arbitrary sites.
func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := false
		for _, candidate := range a.cfg.CORSOrigins {
			if origin != "" && origin == candidate {
				allowed = true
			}
		}
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-MyPOS-Client, X-Request-ID")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
			w.Header().Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) cookieSecure(r *http.Request) bool {
	return a.cfg.CookieSecure || r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

// setRefreshCookie stores the refresh token where web JavaScript cannot
// read it. The path limits the cookie to the auth endpoints.
func (a *API) setRefreshCookie(w http.ResponseWriter, r *http.Request, refreshToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   a.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *API) clearRefreshCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func isWebClient(r *http.Request) bool {
	return r.Header.Get("X-MyPOS-Client") == "web"
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "mypos-api", "version": "v1"})
}

func (a *API) brandPresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": domain.BrandPresets()})
}

type loginLimiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{failures: map[string][]time.Time{}}
}

func (l *loginLimiter) blocked(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prune(key, now)
	return len(l.failures[key]) >= 10
}

func (l *loginLimiter) fail(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prune(key, now)
	l.failures[key] = append(l.failures[key], now)
}

func (l *loginLimiter) succeed(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

func (l *loginLimiter) prune(key string, now time.Time) {
	cutoff := now.Add(-15 * time.Minute)
	kept := l.failures[key][:0]
	for _, at := range l.failures[key] {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	l.failures[key] = kept
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newRefreshToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (a *API) issueAccessToken(userID, sessionID string) (string, time.Time) {
	expiresAt := time.Now().UTC().Add(a.cfg.AccessTokenTTL)
	payload := userID + "." + sessionID + "." + strconv.FormatInt(expiresAt.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(a.cfg.TokenSecret))
	mac.Write([]byte(payload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + signature, expiresAt
}

func (a *API) parseAccessToken(token string) (userID, sessionID string, ok bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || a.cfg.TokenSecret == "" {
		return "", "", false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", "", false
	}
	mac := hmac.New(sha256.New, []byte(a.cfg.TokenSecret))
	mac.Write(payloadBytes)
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return "", "", false
	}
	fields := strings.Split(string(payloadBytes), ".")
	if len(fields) != 3 {
		return "", "", false
	}
	expiresUnix, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil || time.Now().UTC().Unix() > expiresUnix {
		return "", "", false
	}
	return fields[0], fields[1], true
}

func (a *API) writeSession(w http.ResponseWriter, r *http.Request, user domain.AuthUser, session domain.Session, refreshToken string) {
	websites, err := a.repo.WebsitesForUser(r.Context(), user.ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	accessToken, accessExpiresAt := a.issueAccessToken(user.ID, session.ID)
	a.setRefreshCookie(w, r, refreshToken, session.ExpiresAt)
	bodyRefreshToken := refreshToken
	if isWebClient(r) {
		// The web client keeps the refresh token only in the httpOnly
		// cookie, so it is not exposed to JavaScript in the body either.
		bodyRefreshToken = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":       accessToken,
		"access_expires_at":  accessExpiresAt.Format(time.RFC3339),
		"refresh_token":      bodyRefreshToken,
		"refresh_expires_at": session.ExpiresAt.Format(time.RFC3339),
		"token_type":         "Bearer",
		"expires_at":         accessExpiresAt.Format(time.RFC3339),
		"session_id":         session.ID,
		"user":               user.User,
		"websites":           websites,
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if a.cfg.TokenSecret == "" {
		a.writeError(w, r, http.StatusServiceUnavailable, "auth_not_configured", "Authentication is not configured")
		return
	}
	req, ok := decode[loginRequest](a, w, r)
	if !ok {
		return
	}
	email := strings.TrimSpace(strings.ToLower(req.Email))
	limitKey := email + "|" + clientIP(r)
	now := time.Now().UTC()
	if a.logins.blocked(limitKey, now) {
		a.writeError(w, r, http.StatusTooManyRequests, "too_many_login_attempts", "Too many login attempts. Try again later")
		return
	}
	user, err := a.repo.UserByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		a.writeInternalError(w, r, err)
		return
	}
	// Compare against a fixed dummy hash for unknown users so the response
	// time does not reveal whether the email exists.
	passwordHash := "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	if err == nil && user.PasswordHash != "" {
		passwordHash = user.PasswordHash
	}
	passwordOK := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) == nil
	if err != nil || !user.Active || user.PasswordHash == "" || !passwordOK {
		a.logins.fail(limitKey, now)
		a.writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect")
		return
	}
	a.logins.succeed(limitKey)
	refreshToken, err := newRefreshToken()
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	session, err := a.repo.CreateSession(r.Context(), user.ID, hashRefreshToken(refreshToken), r.UserAgent(), now.Add(a.cfg.RefreshTokenTTL))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), "", user.ID, "auth.login", "auth_session", session.ID)
	a.writeSession(w, r, user, session, refreshToken)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (a *API) refresh(w http.ResponseWriter, r *http.Request) {
	if a.cfg.TokenSecret == "" {
		a.writeError(w, r, http.StatusServiceUnavailable, "auth_not_configured", "Authentication is not configured")
		return
	}
	var req refreshRequest
	if r.ContentLength != 0 {
		decoded, ok := decode[refreshRequest](a, w, r)
		if !ok {
			return
		}
		req = decoded
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		// Cookie refresh requires the custom client header. A cross-site
		// form cannot set it, which blocks CSRF against the cookie.
		if !isWebClient(r) {
			a.writeError(w, r, http.StatusForbidden, "csrf_check_failed", "Cookie refresh requires the web client header")
			return
		}
		cookie, err := r.Cookie(refreshCookieName)
		if err != nil || strings.TrimSpace(cookie.Value) == "" {
			a.writeError(w, r, http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid")
			return
		}
		req.RefreshToken = cookie.Value
	}
	hash := hashRefreshToken(req.RefreshToken)
	session, err := a.repo.SessionByRefreshHash(r.Context(), hash)
	if errors.Is(err, repository.ErrNotFound) {
		// A rotated token being presented again means it may have been
		// copied. Revoke the whole session instead of only rejecting it.
		if previous, previousErr := a.repo.SessionByPreviousRefreshHash(r.Context(), hash); previousErr == nil {
			_ = a.repo.RevokeSession(r.Context(), previous.ID, previous.UserID)
			_ = a.repo.Audit(r.Context(), "", previous.UserID, "auth.refresh_reuse_revoked", "auth_session", previous.ID)
		}
		a.writeError(w, r, http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid")
		return
	}
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	now := time.Now().UTC()
	if !session.ActiveAt(now) {
		a.writeError(w, r, http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid")
		return
	}
	user, err := a.repo.UserByID(r.Context(), session.UserID)
	if err != nil || !user.Active {
		a.writeError(w, r, http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid")
		return
	}
	refreshToken, err := newRefreshToken()
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	rotated, err := a.repo.RotateSession(r.Context(), session.ID, hashRefreshToken(refreshToken), now.Add(a.cfg.RefreshTokenTTL))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	a.writeSession(w, r, user, rotated, refreshToken)
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		userID, sessionID, ok := a.parseAccessToken(token)
		if !ok {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		session, err := a.repo.SessionByID(r.Context(), sessionID)
		if err != nil || session.UserID != userID || !session.ActiveAt(time.Now().UTC()) {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		user, err := a.repo.UserByID(r.Context(), userID)
		if err != nil || !user.Active {
			a.writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required")
			return
		}
		ctx := context.WithValue(r.Context(), userKey, user)
		ctx = context.WithValue(ctx, sessionKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUser(r *http.Request) domain.AuthUser {
	user, _ := r.Context().Value(userKey).(domain.AuthUser)
	return user
}

func currentSession(r *http.Request) domain.Session {
	session, _ := r.Context().Value(sessionKey).(domain.Session)
	return session
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	session := currentSession(r)
	if err := a.repo.RevokeSession(r.Context(), session.ID, user.ID); err != nil && !errors.Is(err, repository.ErrNotFound) {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), "", user.ID, "auth.logout", "auth_session", session.ID)
	a.clearRefreshCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) sessions(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	current := currentSession(r)
	sessions, err := a.repo.SessionsForUser(r.Context(), user.ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(sessions))
	for _, session := range sessions {
		data = append(data, map[string]any{
			"id": session.ID, "user_agent": session.UserAgent,
			"created_at": session.CreatedAt.Format(time.RFC3339),
			"expires_at": session.ExpiresAt.Format(time.RFC3339),
			"current":    session.ID == current.ID,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (a *API) revokeSession(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if err := a.repo.RevokeSession(r.Context(), r.PathValue("session_id"), user.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			a.writeError(w, r, http.StatusNotFound, "session_not_found", "Session was not found")
			return
		}
		a.writeInternalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// requireMembership is the tenant gate. A website the user does not belong
// to is reported as not found so its existence is not leaked.
func (a *API) requireMembership(w http.ResponseWriter, r *http.Request) (domain.Membership, bool) {
	membership, err := a.repo.Membership(r.Context(), r.PathValue("website_id"), currentUser(r).ID)
	if errors.Is(err, repository.ErrNotFound) {
		a.writeError(w, r, http.StatusNotFound, "website_not_found", "Website was not found")
		return domain.Membership{}, false
	}
	if err != nil {
		a.writeInternalError(w, r, err)
		return domain.Membership{}, false
	}
	// An archived website rejects operations until the owner unarchives
	// it; unarchive and config export stay reachable for recovery.
	if !membership.WebsiteActive &&
		!strings.HasSuffix(r.URL.Path, "/unarchive") &&
		!strings.HasSuffix(r.URL.Path, "/config-export") {
		a.writeError(w, r, http.StatusForbidden, "website_archived", "This website is archived")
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
	websites, err := a.repo.WebsitesForUser(r.Context(), user.ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user.User, "websites": websites})
}

func (a *API) websites(w http.ResponseWriter, r *http.Request) {
	websites, err := a.repo.WebsitesForUser(r.Context(), currentUser(r).ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": websites})
}

func (a *API) brand(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	brand, err := a.repo.Brand(r.Context(), r.PathValue("website_id"))
	if errors.Is(err, repository.ErrNotFound) {
		a.writeError(w, r, http.StatusNotFound, "brand_not_found", "Brand was not found")
		return
	}
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, brand)
}

func pagination(r *http.Request) (limit, offset int) {
	limit = 50
	if value, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && value > 0 && value <= 200 {
		limit = value
	}
	if value, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && value >= 0 {
		offset = value
	}
	return limit, offset
}

func writeList[T any](w http.ResponseWriter, items []T, total, limit, offset int) {
	if items == nil {
		items = []T{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       items,
		"pagination": map[string]any{"limit": limit, "offset": offset, "total": total},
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
	limit, offset := pagination(r)
	items, total, err := a.repo.Categories(r.Context(), r.PathValue("website_id"), limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, items, total, limit, offset)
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
	created, err := a.repo.AddCategory(r.Context(), membership.WebsiteID, strings.TrimSpace(req.Name))
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "category.create", "category", created.ID)
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) listUnits(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	limit, offset := pagination(r)
	items, total, err := a.repo.Units(r.Context(), r.PathValue("website_id"), limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, items, total, limit, offset)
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
	created, err := a.repo.AddUnit(r.Context(), membership.WebsiteID, strings.TrimSpace(req.Name), strings.TrimSpace(req.Symbol))
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) listSuppliers(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	limit, offset := pagination(r)
	items, total, err := a.repo.Suppliers(r.Context(), r.PathValue("website_id"), limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, items, total, limit, offset)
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
	created, err := a.repo.AddSupplier(r.Context(), membership.WebsiteID, strings.TrimSpace(req.Name), req.Phone, req.Email)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) listProducts(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	limit, offset := pagination(r)
	items, total, err := a.repo.Products(r.Context(), r.PathValue("website_id"), limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, items, total, limit, offset)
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
	created, err := a.repo.AddProduct(r.Context(), req)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "product.create", "product", created.ID)
	writeJSON(w, http.StatusCreated, created)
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
	limit, offset := pagination(r)
	items, total, err := a.repo.RawMaterials(r.Context(), r.PathValue("website_id"), limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, items, total, limit, offset)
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
	created, err := a.repo.AddRawMaterial(r.Context(), req)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *API) writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	if a.logger != nil {
		a.logger.Error("request failed", "error", err, "path", r.URL.Path)
	}
	a.writeError(w, r, http.StatusInternalServerError, "internal_error", "Internal server error")
}

func (a *API) writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	requestID, _ := r.Context().Value(requestIDKey).(string)
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": message, "request_id": requestID},
	})
}
