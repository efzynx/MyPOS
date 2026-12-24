package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (a *API) registerDevice(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name           string `json:"name"`
		Platform       string `json:"platform"`
		ClientDeviceID string `json:"client_device_id"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.ClientDeviceID) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A device name and client device id are required")
		return
	}
	if req.Platform == "" {
		req.Platform = "web"
	}
	device, err := a.repo.RegisterDevice(r.Context(), membership.WebsiteID, currentUser(r).ID,
		strings.TrimSpace(req.Name), req.Platform, strings.TrimSpace(req.ClientDeviceID))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	if device.RevokedAt != nil {
		a.writeError(w, r, http.StatusForbidden, "device_revoked", "This device was revoked")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "device.register", "device", device.ID)
	writeJSON(w, http.StatusCreated, device)
}

func (a *API) listDevices(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	devices, err := a.repo.Devices(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": devices})
}

func (a *API) revokeDevice(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	device, err := a.repo.RevokeDevice(r.Context(), membership.WebsiteID, r.PathValue("device_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "device_not_found", "Device was not found or already revoked")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "device.revoke", "device", device.ID)
	writeJSON(w, http.StatusOK, device)
}

type syncCheckoutPayload struct {
	CustomerName  string                   `json:"customer_name"`
	DueDate       string                   `json:"due_date"`
	DiscountMinor int64                    `json:"discount_minor"`
	Items         []syncCheckoutItem       `json:"items"`
	Payments      []domain.CheckoutPayment `json:"payments"`
}

type syncCheckoutItem struct {
	ProductID              string `json:"product_id"`
	QuantityMilli          int64  `json:"quantity_milli"`
	ExpectedUnitPriceMinor *int64 `json:"expected_unit_price_minor,omitempty"`
}

// processSyncCheckout applies one offline checkout exactly once. The client
// operation id doubles as the checkout idempotency key, so a retry after a
// network drop returns the original sale instead of creating a second one.
// Price and stock changes become conflicts for a human to resolve; they are
// never overwritten silently.
func (a *API) processSyncCheckout(r *http.Request, membership domain.Membership, clientOperationID string, payload json.RawMessage) (status, reason, resultID string) {
	var checkout syncCheckoutPayload
	if err := json.Unmarshal(payload, &checkout); err != nil || len(checkout.Items) == 0 || len(checkout.Payments) == 0 {
		return "rejected", "invalid_payload", ""
	}
	products, _, err := a.repo.Products(r.Context(), membership.WebsiteID, 500, 0)
	if err != nil {
		return "rejected", "catalog_unavailable", ""
	}
	byID := map[string]domain.Product{}
	for _, product := range products {
		byID[product.ID] = product
	}
	items := make([]domain.CheckoutItem, 0, len(checkout.Items))
	for _, item := range checkout.Items {
		product, exists := byID[item.ProductID]
		if !exists {
			return "conflict", "product_missing", ""
		}
		if item.ExpectedUnitPriceMinor != nil && *item.ExpectedUnitPriceMinor != product.PriceMinor {
			return "conflict", "price_changed", ""
		}
		items = append(items, domain.CheckoutItem{ProductID: item.ProductID, QuantityMilli: item.QuantityMilli})
	}
	sale, err := a.repo.Checkout(r.Context(), membership.WebsiteID, currentUser(r).ID,
		"sync:"+clientOperationID, checkout.CustomerName, checkout.DueDate,
		items, checkout.Payments, checkout.DiscountMinor)
	switch {
	case err == nil:
		return "accepted", "", sale.ID
	case errors.Is(err, repository.ErrInsufficientStock):
		return "conflict", "insufficient_stock", ""
	case errors.Is(err, repository.ErrPaymentMismatch):
		return "conflict", "payment_mismatch", ""
	case errors.Is(err, repository.ErrInactiveProduct):
		return "conflict", "inactive_product", ""
	case errors.Is(err, repository.ErrShiftRequired):
		return "conflict", "shift_required", ""
	default:
		return "rejected", "checkout_failed", ""
	}
}

func (a *API) syncBatch(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		DeviceID   string `json:"device_id"`
		Operations []struct {
			ClientOperationID string          `json:"client_operation_id"`
			Type              string          `json:"type"`
			Payload           json.RawMessage `json:"payload"`
		} `json:"operations"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.DeviceID == "" || len(req.Operations) == 0 || len(req.Operations) > 100 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A device id and 1 to 100 operations are required")
		return
	}
	device, err := a.repo.DeviceByID(r.Context(), membership.WebsiteID, req.DeviceID)
	if err != nil {
		a.writeRepoError(w, r, err, "device_not_found", "Device was not found")
		return
	}
	if device.RevokedAt != nil {
		a.writeError(w, r, http.StatusForbidden, "device_revoked", "This device was revoked")
		return
	}
	results := make([]domain.SyncOperation, 0, len(req.Operations))
	for _, input := range req.Operations {
		if strings.TrimSpace(input.ClientOperationID) == "" {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Each operation needs a client operation id")
			return
		}
		// Replay: an operation the server already received returns its
		// stored outcome and is never applied twice.
		if existing, err := a.repo.SyncOperationByClientID(r.Context(), membership.WebsiteID, input.ClientOperationID); err == nil {
			results = append(results, existing)
			continue
		}
		status, reason, resultID := "rejected", "unknown_type", ""
		if input.Type == "sale_checkout" {
			status, reason, resultID = a.processSyncCheckout(r, membership, input.ClientOperationID, input.Payload)
		}
		operation, err := a.repo.SaveSyncOperation(r.Context(), domain.SyncOperation{
			WebsiteID: membership.WebsiteID, DeviceID: device.ID,
			UserID: currentUser(r).ID, ClientOperationID: input.ClientOperationID,
			Type: input.Type, Payload: input.Payload,
			Status: status, Reason: reason, ResultID: resultID,
		})
		if err != nil {
			// A concurrent retry saved it first; return that outcome.
			if existing, lookupErr := a.repo.SyncOperationByClientID(r.Context(), membership.WebsiteID, input.ClientOperationID); lookupErr == nil {
				results = append(results, existing)
				continue
			}
			a.writeInternalError(w, r, err)
			return
		}
		_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "sync."+status, "sync_operation", operation.ID)
		results = append(results, operation)
	}
	_ = a.repo.TouchDevice(r.Context(), device.ID)
	writeJSON(w, http.StatusOK, map[string]any{"data": results})
}

func (a *API) syncStatus(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireMembership(w, r)
	if !ok {
		return
	}
	operations, err := a.repo.SyncOperations(r.Context(), membership.WebsiteID, 100, 0)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	devices, err := a.repo.Devices(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	counts := map[string]int{"accepted": 0, "conflict": 0, "rejected": 0, "discarded": 0}
	conflicts := []domain.SyncOperation{}
	for _, operation := range operations {
		counts[operation.Status]++
		if operation.Status == "conflict" {
			conflicts = append(conflicts, operation)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"counts": counts, "devices": devices,
		"operations": operations, "conflicts": conflicts,
	})
}

func (a *API) resolveSyncOperation(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Action string `json:"action"`
	}](a, w, r)
	if !ok {
		return
	}
	operation, err := a.repo.SyncOperationByID(r.Context(), membership.WebsiteID, r.PathValue("operation_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "operation_not_found", "Sync operation was not found")
		return
	}
	if operation.Status != "conflict" {
		a.writeError(w, r, http.StatusConflict, "not_a_conflict", "Only conflicted operations can be resolved")
		return
	}
	switch req.Action {
	case "discard":
		updated, err := a.repo.UpdateSyncOperation(r.Context(), operation.ID, "discarded", operation.Reason, "")
		if err != nil {
			a.writeInternalError(w, r, err)
			return
		}
		_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "sync.discard", "sync_operation", operation.ID)
		writeJSON(w, http.StatusOK, updated)
	case "retry":
		// Retry re-runs the checkout with current prices and stock; the
		// idempotency key still protects against a double sale.
		status, reason, resultID := a.processSyncCheckout(r, membership, operation.ClientOperationID, operation.Payload)
		updated, err := a.repo.UpdateSyncOperation(r.Context(), operation.ID, status, reason, resultID)
		if err != nil {
			a.writeInternalError(w, r, err)
			return
		}
		_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "sync.retry", "sync_operation", operation.ID)
		writeJSON(w, http.StatusOK, updated)
	default:
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Action must be retry or discard")
	}
}
