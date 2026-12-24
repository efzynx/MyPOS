package httpapi

import (
	"errors"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func (a *API) requireOwner(w http.ResponseWriter, r *http.Request) (domain.Membership, bool) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return membership, false
	}
	if membership.Role != domain.RoleOwner {
		a.writeError(w, r, http.StatusForbidden, "forbidden", "Only the owner can change this")
		return membership, false
	}
	return membership, true
}

func (a *API) writeRepoError(w http.ResponseWriter, r *http.Request, err error, notFoundCode, notFoundMessage string) {
	if errors.Is(err, repository.ErrNotFound) {
		a.writeError(w, r, http.StatusNotFound, notFoundCode, notFoundMessage)
		return
	}
	if errors.Is(err, repository.ErrConflict) {
		a.writeError(w, r, http.StatusConflict, "conflict", "This value is already in use")
		return
	}
	a.writeInternalError(w, r, err)
}

func validLocale(locale string) bool {
	return locale == "en" || locale == "id"
}

func accentContrastOK(color string) bool {
	if !colorPattern.MatchString(color) {
		return false
	}
	channel := func(value string) float64 {
		parsed, _ := strconv.ParseInt(value, 16, 32)
		srgb := float64(parsed) / 255
		if srgb <= 0.03928 {
			return srgb / 12.92
		}
		return math.Pow((srgb+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*channel(color[1:3]) + 0.7152*channel(color[3:5]) + 0.0722*channel(color[5:7])
	contrastWithWhite := 1.05 / (luminance + 0.05)
	return contrastWithWhite >= 3
}

type createWebsiteRequest struct {
	Name     string       `json:"name"`
	Slug     string       `json:"slug"`
	Currency string       `json:"currency"`
	Timezone string       `json:"timezone"`
	Locale   string       `json:"locale"`
	Brand    domain.Brand `json:"brand"`
}

func (a *API) createWebsite(w http.ResponseWriter, r *http.Request) {
	req, ok := decode[createWebsiteRequest](a, w, r)
	if !ok {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Currency == "" {
		req.Currency = "IDR"
	}
	if req.Timezone == "" {
		req.Timezone = "Asia/Jakarta"
	}
	if req.Locale == "" {
		req.Locale = "en"
	}
	if req.Name == "" || !slugPattern.MatchString(req.Slug) || !validLocale(req.Locale) || len(req.Currency) != 3 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name, a valid slug, a three-letter currency, and locale en or id are required")
		return
	}
	brand := req.Brand
	if strings.TrimSpace(brand.Name) == "" {
		brand.Name = req.Name
	}
	if strings.TrimSpace(brand.Initials) == "" {
		brand.Initials = "MP"
	}
	if brand.AccentColor == "" {
		brand.AccentColor = "#087f5b"
	}
	if len([]rune(brand.Initials)) > 4 || !accentContrastOK(brand.AccentColor) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Brand initials must be at most four characters and the accent color must be a hex color with enough contrast on white")
		return
	}
	website, err := a.repo.CreateWebsiteForUser(r.Context(), currentUser(r).ID, domain.Website{
		Name: req.Name, Slug: req.Slug, Currency: strings.ToUpper(req.Currency),
		Timezone: req.Timezone, Locale: req.Locale,
	}, brand)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), website.ID, currentUser(r).ID, "website.create", "website", website.ID)
	createdBrand, _ := a.repo.Brand(r.Context(), website.ID)
	settings, _ := a.repo.Settings(r.Context(), website.ID)
	writeJSON(w, http.StatusCreated, map[string]any{"website": website, "brand": createdBrand, "settings": settings})
}

func (a *API) getWebsite(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	website, err := a.repo.WebsiteByID(r.Context(), r.PathValue("website_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	writeJSON(w, http.StatusOK, website)
}

func (a *API) updateWebsite(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name     *string `json:"name"`
		Currency *string `json:"currency"`
		Timezone *string `json:"timezone"`
		Locale   *string `json:"locale"`
	}](a, w, r)
	if !ok {
		return
	}
	website, err := a.repo.WebsiteByID(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	if req.Name != nil {
		website.Name = strings.TrimSpace(*req.Name)
	}
	if req.Currency != nil {
		website.Currency = strings.ToUpper(strings.TrimSpace(*req.Currency))
	}
	if req.Timezone != nil {
		website.Timezone = strings.TrimSpace(*req.Timezone)
	}
	if req.Locale != nil {
		website.Locale = *req.Locale
	}
	if website.Name == "" || len(website.Currency) != 3 || website.Timezone == "" || !validLocale(website.Locale) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name, a three-letter currency, timezone, and locale en or id are required")
		return
	}
	updated, err := a.repo.UpdateWebsite(r.Context(), website)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "website.update", "website", updated.ID)
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) updateBrand(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[domain.Brand](a, w, r)
	if !ok {
		return
	}
	req.WebsiteID = membership.WebsiteID
	req.Name = strings.TrimSpace(req.Name)
	req.Initials = strings.TrimSpace(req.Initials)
	if req.Name == "" || req.Initials == "" || len([]rune(req.Initials)) > 4 || !accentContrastOK(req.AccentColor) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Brand name, initials up to four characters, and a hex accent color with enough contrast on white are required")
		return
	}
	updated, err := a.repo.UpdateBrand(r.Context(), req)
	if err != nil {
		a.writeRepoError(w, r, err, "brand_not_found", "Brand was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "brand.update", "brand", membership.WebsiteID)
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) getSettings(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	settings, err := a.repo.Settings(r.Context(), r.PathValue("website_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "settings_not_found", "Settings were not found")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (a *API) updateSettings(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		TaxEnabled              *bool   `json:"tax_enabled"`
		TaxRateBps              *int    `json:"tax_rate_bps"`
		ServiceChargeEnabled    *bool   `json:"service_charge_enabled"`
		ServiceChargeBps        *int    `json:"service_charge_bps"`
		RoundingMinor           *int64  `json:"rounding_minor"`
		AllowNegativeStock      *bool   `json:"allow_negative_stock"`
		LowStockThreshold       *int    `json:"low_stock_threshold"`
		RequireShift            *bool   `json:"require_shift"`
		TransactionNumberFormat *string `json:"transaction_number_format"`
		ReceiptCopies           *int    `json:"receipt_copies"`
	}](a, w, r)
	if !ok {
		return
	}
	settings, err := a.repo.Settings(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeRepoError(w, r, err, "settings_not_found", "Settings were not found")
		return
	}
	if req.TaxEnabled != nil {
		settings.TaxEnabled = *req.TaxEnabled
	}
	if req.TaxRateBps != nil {
		settings.TaxRateBps = *req.TaxRateBps
	}
	if req.ServiceChargeEnabled != nil {
		settings.ServiceChargeEnabled = *req.ServiceChargeEnabled
	}
	if req.ServiceChargeBps != nil {
		settings.ServiceChargeBps = *req.ServiceChargeBps
	}
	if req.RoundingMinor != nil {
		settings.RoundingMinor = *req.RoundingMinor
	}
	if req.AllowNegativeStock != nil {
		settings.AllowNegativeStock = *req.AllowNegativeStock
	}
	if req.LowStockThreshold != nil {
		settings.LowStockThreshold = *req.LowStockThreshold
	}
	if req.RequireShift != nil {
		settings.RequireShift = *req.RequireShift
	}
	if req.TransactionNumberFormat != nil {
		settings.TransactionNumberFormat = strings.TrimSpace(*req.TransactionNumberFormat)
	}
	if req.ReceiptCopies != nil {
		settings.ReceiptCopies = *req.ReceiptCopies
	}
	if settings.TaxRateBps < 0 || settings.TaxRateBps > 10000 ||
		settings.ServiceChargeBps < 0 || settings.ServiceChargeBps > 10000 ||
		settings.RoundingMinor < 0 || settings.LowStockThreshold < 0 ||
		settings.TransactionNumberFormat == "" || len(settings.TransactionNumberFormat) > 80 ||
		settings.ReceiptCopies < 1 || settings.ReceiptCopies > 5 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Settings values are outside the allowed range")
		return
	}
	updated, err := a.repo.UpdateSettings(r.Context(), settings)
	if err != nil {
		a.writeRepoError(w, r, err, "settings_not_found", "Settings were not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "settings.update", "website_settings", membership.WebsiteID)
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) listWebsiteUsers(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	users, err := a.repo.WebsiteUsers(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": users})
}

func validRole(role domain.Role) bool {
	return role == domain.RoleOwner || role == domain.RoleWarehouseAdmin || role == domain.RoleCashier
}

func (a *API) createWebsiteUser(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name     string      `json:"name"`
		Email    string      `json:"email"`
		Phone    string      `json:"phone"`
		Locale   string      `json:"locale"`
		Password string      `json:"password"`
		Role     domain.Role `json:"role"`
	}](a, w, r)
	if !ok {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Locale == "" {
		req.Locale = "en"
	}
	if req.Name == "" || !strings.Contains(req.Email, "@") || !validLocale(req.Locale) || !validRole(req.Role) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name, a valid email, locale en or id, and a valid role are required")
		return
	}
	passwordHash := ""
	if existing, err := a.repo.UserByEmail(r.Context(), req.Email); errors.Is(err, repository.ErrNotFound) {
		if len(req.Password) < 8 {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A password of at least eight characters is required for a new user")
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			a.writeInternalError(w, r, err)
			return
		}
		passwordHash = string(hash)
	} else if err != nil {
		a.writeInternalError(w, r, err)
		return
	} else if !existing.Active {
		a.writeError(w, r, http.StatusConflict, "user_inactive", "This user account is inactive")
		return
	}
	created, wasCreated, err := a.repo.AddWebsiteUser(r.Context(), membership.WebsiteID, req.Name, req.Email, req.Phone, req.Locale, passwordHash, req.Role)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "user.add", "user", created.ID)
	status := http.StatusOK
	if wasCreated {
		status = http.StatusCreated
	}
	writeJSON(w, status, created)
}

func (a *API) targetWebsiteUser(w http.ResponseWriter, r *http.Request, websiteID, userID string) (domain.WebsiteUser, bool) {
	users, err := a.repo.WebsiteUsers(r.Context(), websiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return domain.WebsiteUser{}, false
	}
	for _, user := range users {
		if user.ID == userID {
			return user, true
		}
	}
	a.writeError(w, r, http.StatusNotFound, "user_not_found", "User was not found on this website")
	return domain.WebsiteUser{}, false
}

// guardLastOwner blocks demoting, deactivating, or removing the only
// active owner of a website.
func (a *API) guardLastOwner(w http.ResponseWriter, r *http.Request, websiteID string, target domain.WebsiteUser) bool {
	if target.Role != domain.RoleOwner || !target.Active {
		return true
	}
	owners, err := a.repo.CountWebsiteOwners(r.Context(), websiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return false
	}
	if owners <= 1 {
		a.writeError(w, r, http.StatusConflict, "last_owner", "The last active owner cannot be demoted, deactivated, or removed")
		return false
	}
	return true
}

func (a *API) updateWebsiteUser(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	targetID := r.PathValue("user_id")
	if targetID == currentUser(r).ID {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "You cannot change your own role or active status")
		return
	}
	target, ok := a.targetWebsiteUser(w, r, membership.WebsiteID, targetID)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Role   *domain.Role `json:"role"`
		Active *bool        `json:"active"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.Role != nil && !validRole(*req.Role) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Role is invalid")
		return
	}
	losesOwnership := (req.Role != nil && *req.Role != domain.RoleOwner) || (req.Active != nil && !*req.Active)
	if losesOwnership && !a.guardLastOwner(w, r, membership.WebsiteID, target) {
		return
	}
	if req.Role != nil {
		if err := a.repo.UpdateMembershipRole(r.Context(), membership.WebsiteID, targetID, *req.Role); err != nil {
			a.writeRepoError(w, r, err, "user_not_found", "User was not found on this website")
			return
		}
		target.Role = *req.Role
	}
	if req.Active != nil {
		if err := a.repo.SetUserActive(r.Context(), targetID, *req.Active); err != nil {
			a.writeRepoError(w, r, err, "user_not_found", "User was not found")
			return
		}
		target.Active = *req.Active
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "user.update", "user", targetID)
	writeJSON(w, http.StatusOK, target)
}

func (a *API) removeWebsiteUser(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	targetID := r.PathValue("user_id")
	if targetID == currentUser(r).ID {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "You cannot remove yourself from this website")
		return
	}
	target, ok := a.targetWebsiteUser(w, r, membership.WebsiteID, targetID)
	if !ok {
		return
	}
	if !a.guardLastOwner(w, r, membership.WebsiteID, target) {
		return
	}
	if err := a.repo.RemoveMembership(r.Context(), membership.WebsiteID, targetID); err != nil {
		a.writeRepoError(w, r, err, "user_not_found", "User was not found on this website")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "user.remove", "user", targetID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) revokeWebsiteUserSessions(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	targetID := r.PathValue("user_id")
	if _, ok := a.targetWebsiteUser(w, r, membership.WebsiteID, targetID); !ok {
		return
	}
	if err := a.repo.RevokeUserSessions(r.Context(), targetID); err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "user.revoke_sessions", "user", targetID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listPaymentMethods(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireMembership(w, r); !ok {
		return
	}
	methods, err := a.repo.PaymentMethods(r.Context(), r.PathValue("website_id"))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": methods})
}

func validPaymentKind(kind string) bool {
	switch kind {
	case "cash", "card", "transfer", "ewallet", "qris", "credit", "other":
		return true
	default:
		return false
	}
}

func (a *API) createPaymentMethod(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name   string `json:"name"`
		Kind   string `json:"kind"`
		Active *bool  `json:"active"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.Kind == "" {
		req.Kind = "cash"
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	if strings.TrimSpace(req.Name) == "" || !validPaymentKind(req.Kind) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name and a valid payment kind are required")
		return
	}
	created, err := a.repo.AddPaymentMethod(r.Context(), domain.PaymentMethod{
		WebsiteID: membership.WebsiteID, Name: strings.TrimSpace(req.Name), Kind: req.Kind, Active: active,
	})
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "payment_method.create", "payment_method", created.ID)
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) updatePaymentMethod(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	methods, err := a.repo.PaymentMethods(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	var method domain.PaymentMethod
	found := false
	for _, candidate := range methods {
		if candidate.ID == r.PathValue("method_id") {
			method = candidate
			found = true
		}
	}
	if !found {
		a.writeError(w, r, http.StatusNotFound, "payment_method_not_found", "Payment method was not found")
		return
	}
	req, ok := decode[struct {
		Name   *string `json:"name"`
		Kind   *string `json:"kind"`
		Active *bool   `json:"active"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.Name != nil {
		method.Name = strings.TrimSpace(*req.Name)
	}
	if req.Kind != nil {
		method.Kind = *req.Kind
	}
	if req.Active != nil {
		method.Active = *req.Active
	}
	if method.Name == "" || !validPaymentKind(method.Kind) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name and a valid payment kind are required")
		return
	}
	updated, err := a.repo.UpdatePaymentMethod(r.Context(), method)
	if err != nil {
		a.writeRepoError(w, r, err, "payment_method_not_found", "Payment method was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "payment_method.update", "payment_method", updated.ID)
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) updateProfile(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	req, ok := decode[struct {
		Name   *string `json:"name"`
		Phone  *string `json:"phone"`
		Locale *string `json:"locale"`
	}](a, w, r)
	if !ok {
		return
	}
	name, phone, locale := user.Name, user.Phone, user.Locale
	if locale == "" {
		locale = "en"
	}
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if req.Phone != nil {
		phone = strings.TrimSpace(*req.Phone)
	}
	if req.Locale != nil {
		locale = *req.Locale
	}
	if name == "" || !validLocale(locale) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Name and locale en or id are required")
		return
	}
	updated, err := a.repo.UpdateProfile(r.Context(), user.ID, name, phone, locale)
	if err != nil {
		a.writeRepoError(w, r, err, "user_not_found", "User was not found")
		return
	}
	websites, err := a.repo.WebsitesForUser(r.Context(), user.ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": updated.User, "websites": websites})
}

func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	req, ok := decode[struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}](a, w, r)
	if !ok {
		return
	}
	if len(req.NewPassword) < 8 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "The new password must be at least eight characters")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)) != nil {
		a.writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "Current password is incorrect")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	if err := a.repo.UpdatePassword(r.Context(), user.ID, string(hash)); err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	// Credential changes revoke every other session, per the profile rules.
	if err := a.repo.RevokeUserSessionsExcept(r.Context(), user.ID, currentSession(r).ID); err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), "", user.ID, "auth.password_change", "user", user.ID)
	w.WriteHeader(http.StatusNoContent)
}
