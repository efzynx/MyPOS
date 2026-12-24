package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

// Inventory and purchasing are owner and warehouse-admin work. Cashiers
// keep product visibility through the catalog endpoints, not stock value.
func (a *API) requireInventoryManager(w http.ResponseWriter, r *http.Request) (domain.Membership, bool) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return membership, false
	}
	if !membership.Role.CanManageMasterData() {
		a.writeError(w, r, http.StatusForbidden, "forbidden", "This role cannot manage inventory")
		return membership, false
	}
	return membership, true
}

func (a *API) lowThresholdMilli(r *http.Request, websiteID string) int64 {
	settings, err := a.repo.Settings(r.Context(), websiteID)
	if err != nil {
		return 5000
	}
	return int64(settings.LowStockThreshold) * 1000
}

func (a *API) listStock(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	balances, err := a.repo.StockBalances(r.Context(), membership.WebsiteID, a.lowThresholdMilli(r, membership.WebsiteID))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	if r.URL.Query().Get("low_stock") == "true" {
		filtered := []domain.StockBalance{}
		for _, balance := range balances {
			if balance.LowStock {
				filtered = append(filtered, balance)
			}
		}
		balances = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": balances})
}

func (a *API) listStockMovements(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	movements, total, err := a.repo.StockMovements(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeList(w, movements, total, limit, offset)
}

func (a *API) adjustStock(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		ItemType      string `json:"item_type"`
		ItemID        string `json:"item_id"`
		DeltaMilli    int64  `json:"quantity_delta_milli"`
		UnitCostMinor int64  `json:"unit_cost_minor"`
		Reason        string `json:"reason"`
	}](a, w, r)
	if !ok {
		return
	}
	if (req.ItemType != "product" && req.ItemType != "raw_material") || req.ItemID == "" ||
		req.DeltaMilli == 0 || req.UnitCostMinor < 0 || strings.TrimSpace(req.Reason) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Item, a non-zero quantity change, and a reason are required")
		return
	}
	settings, err := a.repo.Settings(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	movement, err := a.repo.AdjustStock(r.Context(), membership.WebsiteID, currentUser(r).ID,
		req.ItemType, req.ItemID, req.DeltaMilli, req.UnitCostMinor, strings.TrimSpace(req.Reason), settings.AllowNegativeStock)
	if errors.Is(err, repository.ErrInsufficientStock) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "insufficient_stock", "Stock would become negative and this website does not allow negative stock")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "item_not_found", "Item was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "stock.adjust", "stock_movement", movement.ID)
	writeJSON(w, http.StatusCreated, movement)
}

func (a *API) inventorySummary(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	summary, err := a.repo.InventorySummary(r.Context(), membership.WebsiteID, a.lowThresholdMilli(r, membership.WebsiteID))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

type createPurchaseRequest struct {
	SupplierID    string `json:"supplier_id"`
	Number        string `json:"number"`
	ExpectedAt    string `json:"expected_at"`
	DiscountMinor int64  `json:"discount_minor"`
	TaxMinor      int64  `json:"tax_minor"`
	ShippingMinor int64  `json:"shipping_minor"`
	Note          string `json:"note"`
	Items         []struct {
		ItemType             string `json:"item_type"`
		ItemID               string `json:"item_id"`
		QuantityOrderedMilli int64  `json:"quantity_ordered_milli"`
		UnitCostMinor        int64  `json:"unit_cost_minor"`
	} `json:"items"`
}

func (a *API) createPurchase(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[createPurchaseRequest](a, w, r)
	if !ok {
		return
	}
	if req.SupplierID == "" || len(req.Items) == 0 || req.DiscountMinor < 0 || req.TaxMinor < 0 || req.ShippingMinor < 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Supplier and at least one item are required")
		return
	}
	items := make([]domain.PurchaseItem, 0, len(req.Items))
	for _, item := range req.Items {
		if (item.ItemType != "product" && item.ItemType != "raw_material") || item.ItemID == "" ||
			item.QuantityOrderedMilli <= 0 || item.UnitCostMinor < 0 {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Each item needs a type, item, positive quantity, and non-negative unit cost")
			return
		}
		items = append(items, domain.PurchaseItem{
			ItemType: item.ItemType, ItemID: item.ItemID,
			QuantityOrderedMilli: item.QuantityOrderedMilli, UnitCostMinor: item.UnitCostMinor,
		})
	}
	number := strings.TrimSpace(req.Number)
	if number == "" {
		number = fmt.Sprintf("PO-%s", time.Now().UTC().Format("20060102-150405"))
	}
	var expectedAt *time.Time
	if req.ExpectedAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.ExpectedAt)
		if err != nil {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Expected date must be RFC3339")
			return
		}
		expectedAt = &parsed
	}
	purchase, err := a.repo.CreatePurchase(r.Context(), currentUser(r).ID, domain.Purchase{
		WebsiteID: membership.WebsiteID, SupplierID: req.SupplierID, Number: number,
		ExpectedAt: expectedAt, DiscountMinor: req.DiscountMinor, TaxMinor: req.TaxMinor,
		ShippingMinor: req.ShippingMinor, Note: req.Note,
	}, items)
	if err != nil {
		a.writeRepoError(w, r, err, "supplier_or_item_not_found", "Supplier or item was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "purchase.create", "purchase", purchase.ID)
	writeJSON(w, http.StatusCreated, purchase)
}

func (a *API) listPurchases(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	purchases, total, err := a.repo.Purchases(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filtered := []domain.Purchase{}
		for _, purchase := range purchases {
			if purchase.Status == status {
				filtered = append(filtered, purchase)
			}
		}
		purchases = filtered
	}
	writeList(w, purchases, total, limit, offset)
}

func (a *API) getPurchase(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	purchase, err := a.repo.PurchaseByID(r.Context(), membership.WebsiteID, r.PathValue("purchase_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "purchase_not_found", "Purchase was not found")
		return
	}
	payments, err := a.repo.PurchasePayments(r.Context(), membership.WebsiteID, purchase.ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"purchase": purchase, "payments": payments})
}

func (a *API) receivePurchase(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		IdempotencyKey string               `json:"idempotency_key"`
		Items          []domain.ReceiveItem `json:"items"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.IdempotencyKey) == "" || len(req.Items) == 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "An idempotency key and at least one received item are required")
		return
	}
	receipt, err := a.repo.ReceivePurchase(r.Context(), membership.WebsiteID, r.PathValue("purchase_id"),
		currentUser(r).ID, strings.TrimSpace(req.IdempotencyKey), req.Items)
	if errors.Is(err, repository.ErrOverReceive) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "over_receive", "Received quantity exceeds the ordered quantity")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "purchase_not_found", "Purchase or item was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "purchase.receive", "purchase", receipt.PurchaseID)
	status := http.StatusCreated
	if receipt.Replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, receipt)
}

func (a *API) recordPurchasePayment(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		PaymentMethodID string `json:"payment_method_id"`
		AmountMinor     int64  `json:"amount_minor"`
		Note            string `json:"note"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.AmountMinor <= 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Payment amount must be positive")
		return
	}
	payment, purchase, err := a.repo.RecordPurchasePayment(r.Context(), membership.WebsiteID,
		r.PathValue("purchase_id"), currentUser(r).ID, req.PaymentMethodID, req.AmountMinor, req.Note)
	if errors.Is(err, repository.ErrOverpay) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "overpay", "Payment exceeds the purchase total")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "purchase_not_found", "Purchase was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "purchase.payment", "purchase", purchase.ID)
	writeJSON(w, http.StatusCreated, map[string]any{"payment": payment, "purchase": purchase})
}

func (a *API) listJournals(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	entries, err := a.repo.JournalEntries(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": entries})
}
