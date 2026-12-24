package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (a *API) createRecipe(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		ProductID           string `json:"product_id"`
		YieldMilli          int64  `json:"yield_milli"`
		AdditionalCostMinor int64  `json:"additional_cost_minor"`
		DeductOnSale        bool   `json:"deduct_on_sale"`
		Activate            bool   `json:"activate"`
		Note                string `json:"note"`
		Items               []struct {
			RawMaterialID string `json:"raw_material_id"`
			QuantityMilli int64  `json:"quantity_milli"`
		} `json:"items"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.ProductID == "" || req.YieldMilli <= 0 || req.AdditionalCostMinor < 0 || len(req.Items) == 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Product, a positive yield, and at least one ingredient are required")
		return
	}
	items := make([]domain.RecipeItem, 0, len(req.Items))
	for _, item := range req.Items {
		if item.RawMaterialID == "" || item.QuantityMilli <= 0 {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Each ingredient needs a raw material and a positive quantity")
			return
		}
		items = append(items, domain.RecipeItem{RawMaterialID: item.RawMaterialID, QuantityMilli: item.QuantityMilli})
	}
	recipe, err := a.repo.CreateRecipe(r.Context(), membership.WebsiteID, currentUser(r).ID, domain.Recipe{
		ProductID: req.ProductID, YieldMilli: req.YieldMilli,
		AdditionalCostMinor: req.AdditionalCostMinor, DeductOnSale: req.DeductOnSale,
		Note: req.Note, Items: items,
	}, req.Activate)
	if err != nil {
		a.writeRepoError(w, r, err, "product_or_material_not_found", "Product or raw material was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "recipe.create", "recipe", recipe.ID)
	writeJSON(w, http.StatusCreated, recipe)
}

func (a *API) listRecipes(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	recipes, err := a.repo.Recipes(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": recipes})
}

func (a *API) activateRecipe(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	recipe, err := a.repo.ActivateRecipe(r.Context(), membership.WebsiteID, r.PathValue("recipe_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "recipe_not_found", "Recipe was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "recipe.activate", "recipe", recipe.ID)
	writeJSON(w, http.StatusOK, recipe)
}

func (a *API) runProduction(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		RecipeID         string `json:"recipe_id"`
		IdempotencyKey   string `json:"idempotency_key"`
		BatchesMilli     int64  `json:"batches_milli"`
		ActualYieldMilli int64  `json:"actual_yield_milli"`
		WasteMilli       int64  `json:"waste_milli"`
		Note             string `json:"note"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.RecipeID == "" || strings.TrimSpace(req.IdempotencyKey) == "" || req.BatchesMilli <= 0 ||
		req.ActualYieldMilli < 0 || req.WasteMilli < 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Recipe, idempotency key, and a positive batch count are required")
		return
	}
	production, err := a.repo.RunProduction(r.Context(), membership.WebsiteID, currentUser(r).ID,
		req.RecipeID, strings.TrimSpace(req.IdempotencyKey), req.BatchesMilli,
		req.ActualYieldMilli, req.WasteMilli, req.Note)
	if errors.Is(err, repository.ErrInsufficientStock) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "insufficient_stock", "Ingredient stock is not enough for this production run")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "recipe_not_found", "Recipe was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "production.run", "production", production.ID)
	status := http.StatusCreated
	if production.Replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, production)
}

func (a *API) listProductions(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	productions, err := a.repo.Productions(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": productions})
}

func (a *API) recordWaste(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		ItemType      string `json:"item_type"`
		ItemID        string `json:"item_id"`
		QuantityMilli int64  `json:"quantity_milli"`
		Reason        string `json:"reason"`
	}](a, w, r)
	if !ok {
		return
	}
	if (req.ItemType != "product" && req.ItemType != "raw_material") || req.ItemID == "" ||
		req.QuantityMilli <= 0 || strings.TrimSpace(req.Reason) == "" {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Item, a positive quantity, and a reason are required")
		return
	}
	record, err := a.repo.RecordWaste(r.Context(), membership.WebsiteID, currentUser(r).ID,
		req.ItemType, req.ItemID, req.QuantityMilli, strings.TrimSpace(req.Reason))
	if errors.Is(err, repository.ErrInsufficientStock) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "insufficient_stock", "Stock is not enough for this waste record")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "item_not_found", "Item was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "waste.record", "waste_record", record.ID)
	writeJSON(w, http.StatusCreated, record)
}

func (a *API) listWaste(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	records, err := a.repo.WasteRecords(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": records})
}

func (a *API) createOpname(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Note string `json:"note"`
	}](a, w, r)
	if !ok {
		return
	}
	session, err := a.repo.CreateOpname(r.Context(), membership.WebsiteID, currentUser(r).ID, req.Note)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "opname.create", "opname_session", session.ID)
	writeJSON(w, http.StatusCreated, session)
}

func (a *API) listOpname(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	sessions, err := a.repo.OpnameSessions(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": sessions})
}

func (a *API) getOpname(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	session, err := a.repo.OpnameByID(r.Context(), membership.WebsiteID, r.PathValue("session_id"))
	if err != nil {
		a.writeRepoError(w, r, err, "opname_not_found", "Opname session was not found")
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (a *API) countOpname(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireInventoryManager(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Counts []struct {
			OpnameItemID         string `json:"opname_item_id"`
			CountedQuantityMilli int64  `json:"counted_quantity_milli"`
		} `json:"counts"`
	}](a, w, r)
	if !ok {
		return
	}
	if len(req.Counts) == 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "At least one count is required")
		return
	}
	counts := map[string]int64{}
	for _, count := range req.Counts {
		if count.OpnameItemID == "" || count.CountedQuantityMilli < 0 {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Each count needs an item and a non-negative quantity")
			return
		}
		counts[count.OpnameItemID] = count.CountedQuantityMilli
	}
	session, err := a.repo.CountOpname(r.Context(), membership.WebsiteID, r.PathValue("session_id"), counts)
	if err != nil {
		a.writeRepoError(w, r, err, "opname_not_found", "Opname session was not found")
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (a *API) transitionOpname(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var membership domain.Membership
		var ok bool
		if action == "approve" || action == "post" {
			membership, ok = a.requireOwner(w, r)
		} else {
			membership, ok = a.requireInventoryManager(w, r)
		}
		if !ok {
			return
		}
		session, err := a.repo.TransitionOpname(r.Context(), membership.WebsiteID,
			r.PathValue("session_id"), currentUser(r).ID, action)
		if err != nil {
			a.writeRepoError(w, r, err, "opname_not_found", "Opname session was not found or the transition is not allowed")
			return
		}
		_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "opname."+action, "opname_session", session.ID)
		writeJSON(w, http.StatusOK, session)
	}
}
