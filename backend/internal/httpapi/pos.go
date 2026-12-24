package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

// Checkout and shifts are owner and cashier work. Warehouse admins keep
// inventory access but do not run the register.
func (a *API) requireCashier(w http.ResponseWriter, r *http.Request) (domain.Membership, bool) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return membership, false
	}
	if membership.Role != domain.RoleOwner && membership.Role != domain.RoleCashier {
		a.writeError(w, r, http.StatusForbidden, "forbidden", "This role cannot run the register")
		return membership, false
	}
	return membership, true
}

func (a *API) listCatalog(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	catalog, err := a.repo.Catalog(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": catalog})
}

func (a *API) openShift(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		OpeningCashMinor int64 `json:"opening_cash_minor"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.OpeningCashMinor < 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Opening cash cannot be negative")
		return
	}
	shift, err := a.repo.OpenShift(r.Context(), membership.WebsiteID, currentUser(r).ID, req.OpeningCashMinor)
	if errors.Is(err, repository.ErrShiftAlreadyOpen) {
		a.writeError(w, r, http.StatusConflict, "shift_already_open", "You already have an open shift on this website")
		return
	}
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "shift.open", "shift", shift.ID)
	writeJSON(w, http.StatusCreated, shift)
}

func (a *API) currentShift(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	shift, err := a.repo.CurrentShift(r.Context(), membership.WebsiteID, currentUser(r).ID)
	if errors.Is(err, repository.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"shift": nil})
		return
	}
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shift": shift})
}

func (a *API) listShifts(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	if membership.Role == domain.RoleWarehouseAdmin {
		a.writeError(w, r, http.StatusForbidden, "forbidden", "This role cannot view shifts")
		return
	}
	limit, offset := pagination(r)
	shifts, err := a.repo.Shifts(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": shifts})
}

func (a *API) shiftCashMovement(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		MovementType string `json:"movement_type"`
		AmountMinor  int64  `json:"amount_minor"`
		Reason       string `json:"reason"`
	}](a, w, r)
	if !ok {
		return
	}
	if (req.MovementType != "cash_in" && req.MovementType != "cash_out") || req.AmountMinor <= 0 || strings.TrimSpace(req.Reason) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Movement type, a positive amount, and a reason are required")
		return
	}
	shift, err := a.repo.ShiftCashMovement(r.Context(), membership.WebsiteID, r.PathValue("shift_id"),
		currentUser(r).ID, req.MovementType, req.AmountMinor, strings.TrimSpace(req.Reason))
	if err != nil {
		a.writeRepoError(w, r, err, "shift_not_found", "Shift was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "shift.cash_movement", "shift", shift.ID)
	writeJSON(w, http.StatusCreated, shift)
}

func (a *API) closeShift(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		CountedCashMinor int64  `json:"counted_cash_minor"`
		Note             string `json:"note"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.CountedCashMinor < 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Counted cash cannot be negative")
		return
	}
	shift, err := a.repo.CloseShift(r.Context(), membership.WebsiteID, r.PathValue("shift_id"),
		currentUser(r).ID, req.CountedCashMinor, req.Note)
	if errors.Is(err, repository.ErrVarianceNoteRequired) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "variance_note_required", "A note is required when counted cash differs from expected cash")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "shift_not_found", "Shift was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "shift.close", "shift", shift.ID)
	writeJSON(w, http.StatusOK, shift)
}

func (a *API) checkout(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		IdempotencyKey string                   `json:"idempotency_key"`
		DiscountMinor  int64                    `json:"discount_minor"`
		CustomerName   string                   `json:"customer_name"`
		DueDate        string                   `json:"due_date"`
		Items          []domain.CheckoutItem    `json:"items"`
		Payments       []domain.CheckoutPayment `json:"payments"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.IdempotencyKey) == "" || len(req.Items) == 0 || len(req.Payments) == 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "An idempotency key, items, and payments are required")
		return
	}
	for _, item := range req.Items {
		if item.ProductID == "" || item.QuantityMilli <= 0 {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Each item needs a product and a positive quantity")
			return
		}
	}
	sale, err := a.repo.Checkout(r.Context(), membership.WebsiteID, currentUser(r).ID,
		strings.TrimSpace(req.IdempotencyKey), strings.TrimSpace(req.CustomerName), strings.TrimSpace(req.DueDate), req.Items, req.Payments, req.DiscountMinor)
	switch {
	case errors.Is(err, repository.ErrShiftRequired):
		a.writeError(w, r, http.StatusUnprocessableEntity, "shift_required", "Open a shift before checkout")
		return
	case errors.Is(err, repository.ErrInsufficientStock):
		a.writeError(w, r, http.StatusUnprocessableEntity, "insufficient_stock", "Stock is not enough for this sale")
		return
	case errors.Is(err, repository.ErrPaymentMismatch):
		a.writeError(w, r, http.StatusUnprocessableEntity, "payment_mismatch", "Payments must exactly cover the sale total, and cash tendered cannot be less than the cash amount")
		return
	case errors.Is(err, repository.ErrInactiveProduct):
		a.writeError(w, r, http.StatusUnprocessableEntity, "inactive_product", "Inactive products cannot be sold")
		return
	case err != nil:
		a.writeRepoError(w, r, err, "product_or_payment_not_found", "Product or payment method was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "sale.checkout", "sale", sale.ID)
	status := http.StatusCreated
	if sale.Replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, sale)
}

func (a *API) listSales(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	sales, total, err := a.repo.Sales(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, sales, total, limit, offset)
}

func (a *API) getSale(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	sale, err := a.repo.SaleByID(r.Context(), membership.WebsiteID, r.PathValue("sale_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "sale_not_found", "Sale was not found")
		return
	}
	// The sale payload doubles as the receipt: it carries the brand and
	// price snapshot from checkout time, so reprints stay unchanged.
	writeJSON(w, http.StatusOK, sale)
}

func (a *API) voidSale(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Reason string `json:"reason"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A void reason is required")
		return
	}
	sale, err := a.repo.VoidSale(r.Context(), membership.WebsiteID, r.PathValue("sale_id"),
		currentUser(r).ID, strings.TrimSpace(req.Reason))
	if err != nil {
		a.writeRepoError(w, r, err, "sale_not_found", "Sale was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "sale.void", "sale", sale.ID)
	writeJSON(w, http.StatusOK, sale)
}

func (a *API) returnSale(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireCashier(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		RefundKind string              `json:"refund_kind"`
		Reason     string              `json:"reason"`
		Items      []domain.ReturnItem `json:"items"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Reason) == "" || len(req.Items) == 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A return reason and at least one item are required")
		return
	}
	refundKind := req.RefundKind
	if refundKind == "" {
		refundKind = "cash"
	}
	saleReturn, err := a.repo.ReturnSale(r.Context(), membership.WebsiteID, r.PathValue("sale_id"),
		currentUser(r).ID, refundKind, strings.TrimSpace(req.Reason), req.Items)
	if err != nil {
		a.writeRepoError(w, r, err, "sale_not_found", "Sale or item was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "sale.return", "sale", saleReturn.SaleID)
	writeJSON(w, http.StatusCreated, saleReturn)
}

func (a *API) salesSummary(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	summary, err := a.repo.SalesSummary(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
