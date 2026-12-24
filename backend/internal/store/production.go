package store

import (
	"context"
	"sort"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (s *Store) ensureProductionMaps() {
	if s.recipes == nil {
		s.recipes = map[string]domain.Recipe{}
	}
	if s.productions == nil {
		s.productions = map[string]domain.Production{}
	}
	if s.opnameSessions == nil {
		s.opnameSessions = map[string]domain.OpnameSession{}
	}
}

func (s *Store) decorateRecipe(recipe domain.Recipe) domain.Recipe {
	if product, ok := s.products[recipe.ProductID]; ok {
		recipe.ProductName = product.Name
		recipe.PriceMinor = product.PriceMinor
	}
	batchCost := recipe.AdditionalCostMinor
	for i, item := range recipe.Items {
		balance := s.balances[balanceKey(recipe.WebsiteID, "raw_material", item.RawMaterialID)]
		if material, ok := s.rawMaterials[item.RawMaterialID]; ok {
			recipe.Items[i].RawMaterialName = material.Name
		}
		recipe.Items[i].UnitCostMinor = balance.AverageCostMinor
		recipe.Items[i].LineCostMinor = domain.LineValueMinor(item.QuantityMilli, balance.AverageCostMinor)
		batchCost += recipe.Items[i].LineCostMinor
	}
	recipe.BatchCostMinor = batchCost
	if recipe.YieldMilli > 0 {
		recipe.UnitCostMinor = batchCost * 1000 / recipe.YieldMilli
	}
	recipe.MarginMinor = recipe.PriceMinor - recipe.UnitCostMinor
	return recipe
}

func (s *Store) CreateRecipe(_ context.Context, websiteID, userID string, recipe domain.Recipe, activate bool) (domain.Recipe, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	product, ok := s.products[recipe.ProductID]
	if !ok || product.WebsiteID != websiteID {
		return domain.Recipe{}, repository.ErrNotFound
	}
	for _, item := range recipe.Items {
		material, ok := s.rawMaterials[item.RawMaterialID]
		if !ok || material.WebsiteID != websiteID {
			return domain.Recipe{}, repository.ErrNotFound
		}
	}
	version := 1
	for _, existing := range s.recipes {
		if existing.WebsiteID == websiteID && existing.ProductID == recipe.ProductID && existing.Version >= version {
			version = existing.Version + 1
		}
	}
	recipe.ID = s.nextID("rcp")
	recipe.WebsiteID = websiteID
	recipe.Version = version
	recipe.Status = "draft"
	recipe.CreatedAt = time.Now().UTC()
	for i := range recipe.Items {
		recipe.Items[i].ID = s.nextID("rit")
	}
	if activate {
		for id, existing := range s.recipes {
			if existing.WebsiteID == websiteID && existing.ProductID == recipe.ProductID && existing.Status == "active" {
				existing.Status = "archived"
				s.recipes[id] = existing
			}
		}
		recipe.Status = "active"
	}
	s.recipes[recipe.ID] = recipe
	return s.decorateRecipe(recipe), nil
}

func (s *Store) Recipes(_ context.Context, websiteID string, limit, offset int) ([]domain.Recipe, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	out := []domain.Recipe{}
	for _, recipe := range s.recipes {
		if recipe.WebsiteID == websiteID {
			out = append(out, s.decorateRecipe(recipe))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) RecipeByID(_ context.Context, websiteID, recipeID string) (domain.Recipe, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	recipe, ok := s.recipes[recipeID]
	if !ok || recipe.WebsiteID != websiteID {
		return domain.Recipe{}, repository.ErrNotFound
	}
	return s.decorateRecipe(recipe), nil
}

func (s *Store) ActivateRecipe(_ context.Context, websiteID, recipeID string) (domain.Recipe, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	recipe, ok := s.recipes[recipeID]
	if !ok || recipe.WebsiteID != websiteID {
		return domain.Recipe{}, repository.ErrNotFound
	}
	for id, existing := range s.recipes {
		if existing.WebsiteID == websiteID && existing.ProductID == recipe.ProductID && existing.Status == "active" && id != recipeID {
			existing.Status = "archived"
			s.recipes[id] = existing
		}
	}
	recipe.Status = "active"
	s.recipes[recipe.ID] = recipe
	return s.decorateRecipe(recipe), nil
}

func (s *Store) activeRecipeLocked(websiteID, productID string) (domain.Recipe, bool) {
	s.ensureProductionMaps()
	for _, recipe := range s.recipes {
		if recipe.WebsiteID == websiteID && recipe.ProductID == productID && recipe.Status == "active" {
			return recipe, true
		}
	}
	return domain.Recipe{}, false
}

func (s *Store) RunProduction(_ context.Context, websiteID, userID, recipeID, idempotencyKey string, batchesMilli, actualYieldMilli, wasteMilli int64, note string) (domain.Production, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	for _, production := range s.productions {
		if production.WebsiteID == websiteID && production.IdempotencyKey == idempotencyKey {
			production.Replayed = true
			return s.decorateProduction(production), nil
		}
	}
	recipe, ok := s.recipes[recipeID]
	if !ok || recipe.WebsiteID != websiteID {
		return domain.Production{}, repository.ErrNotFound
	}
	settings := s.settings[websiteID]
	// Validate ingredient availability for the whole run first, so a
	// failed production never consumes ingredients halfway.
	type consumption struct {
		item     domain.RecipeItem
		quantity int64
		unitCost int64
	}
	consumptions := []consumption{}
	ingredientCost := int64(0)
	for _, item := range recipe.Items {
		quantity := item.QuantityMilli * batchesMilli / 1000
		balance := s.balances[balanceKey(websiteID, "raw_material", item.RawMaterialID)]
		if !settings.AllowNegativeStock && balance.QuantityMilli < quantity {
			return domain.Production{}, repository.ErrInsufficientStock
		}
		consumptions = append(consumptions, consumption{item: item, quantity: quantity, unitCost: balance.AverageCostMinor})
		ingredientCost += domain.LineValueMinor(quantity, balance.AverageCostMinor)
	}
	additionalCost := recipe.AdditionalCostMinor * batchesMilli / 1000
	totalCost := ingredientCost + additionalCost
	plannedYield := recipe.YieldMilli * batchesMilli / 1000
	wasteCost := int64(0)
	if wasteMilli > 0 && actualYieldMilli+wasteMilli > 0 {
		wasteCost = totalCost * wasteMilli / (actualYieldMilli + wasteMilli)
	}
	unitCost := int64(0)
	if actualYieldMilli > 0 {
		unitCost = (totalCost - wasteCost) * 1000 / actualYieldMilli
	}
	production := domain.Production{
		ID: s.nextID("prd"), WebsiteID: websiteID, RecipeID: recipeID,
		ProductID: recipe.ProductID, BatchesMilli: batchesMilli,
		PlannedYieldMilli: plannedYield, ActualYieldMilli: actualYieldMilli,
		WasteMilli: wasteMilli, IngredientCostMinor: ingredientCost,
		AdditionalCostMinor: additionalCost, WasteCostMinor: wasteCost,
		UnitCostMinor: unitCost, IdempotencyKey: idempotencyKey,
		Note: note, CreatedAt: time.Now().UTC(),
	}
	for _, entry := range consumptions {
		s.applyMovementLocked(websiteID, userID, "raw_material", entry.item.RawMaterialID,
			"production_consume", -entry.quantity, entry.unitCost, "production", production.ID, "")
	}
	if actualYieldMilli > 0 {
		s.applyMovementLocked(websiteID, userID, "product", recipe.ProductID,
			"production_output", actualYieldMilli, unitCost, "production", production.ID, "")
	}
	s.productions[production.ID] = production
	lines := []domain.JournalLine{}
	if actualYieldMilli > 0 {
		lines = append(lines, domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", DebitMinor: totalCost - wasteCost})
	}
	if wasteCost > 0 {
		lines = append(lines, domain.JournalLine{AccountCode: "5200", AccountName: "Waste expense", DebitMinor: wasteCost})
	}
	lines = append(lines, domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", CreditMinor: ingredientCost})
	if additionalCost > 0 {
		lines = append(lines, domain.JournalLine{AccountCode: "2100", AccountName: "Accounts payable", CreditMinor: additionalCost})
	}
	s.addJournalLocked(websiteID, userID, "production", production.ID, "Production run", lines)
	return s.decorateProduction(production), nil
}

func (s *Store) decorateProduction(production domain.Production) domain.Production {
	if product, ok := s.products[production.ProductID]; ok {
		production.ProductName = product.Name
	}
	return production
}

func (s *Store) Productions(_ context.Context, websiteID string, limit, offset int) ([]domain.Production, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureProductionMaps()
	out := []domain.Production{}
	for _, production := range s.productions {
		if production.WebsiteID == websiteID {
			out = append(out, s.decorateProduction(production))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) RecordWaste(_ context.Context, websiteID, userID, itemType, itemID string, quantityMilli int64, reason string) (domain.WasteRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	name, _, ok := s.itemName(websiteID, itemType, itemID)
	if !ok {
		return domain.WasteRecord{}, repository.ErrNotFound
	}
	settings := s.settings[websiteID]
	balance := s.balances[balanceKey(websiteID, itemType, itemID)]
	if !settings.AllowNegativeStock && balance.QuantityMilli < quantityMilli {
		return domain.WasteRecord{}, repository.ErrInsufficientStock
	}
	value := domain.LineValueMinor(quantityMilli, balance.AverageCostMinor)
	record := domain.WasteRecord{
		ID: s.nextID("wst"), WebsiteID: websiteID, ItemType: itemType, ItemID: itemID,
		ItemName: name, QuantityMilli: quantityMilli, ValueMinor: value,
		Reason: reason, CreatedAt: time.Now().UTC(),
	}
	s.applyMovementLocked(websiteID, userID, itemType, itemID, "waste",
		-quantityMilli, balance.AverageCostMinor, "waste", record.ID, reason)
	s.wasteRecords = append(s.wasteRecords, record)
	if value > 0 {
		s.addJournalLocked(websiteID, userID, "waste", record.ID, "Waste: "+reason,
			[]domain.JournalLine{
				{AccountCode: "5200", AccountName: "Waste expense", DebitMinor: value},
				{AccountCode: "1300", AccountName: "Inventory", CreditMinor: value},
			})
	}
	return record, nil
}

func (s *Store) WasteRecords(_ context.Context, websiteID string, limit, offset int) ([]domain.WasteRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.WasteRecord{}
	for _, record := range s.wasteRecords {
		if record.WebsiteID == websiteID {
			out = append(out, record)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) decorateOpname(session domain.OpnameSession) domain.OpnameSession {
	total := int64(0)
	for i, item := range session.Items {
		name, _, _ := s.itemName(session.WebsiteID, item.ItemType, item.ItemID)
		session.Items[i].ItemName = name
		if item.CountedQuantityMilli != nil {
			variance := *item.CountedQuantityMilli - item.SystemQuantityMilli
			session.Items[i].VarianceMilli = &variance
			session.Items[i].VarianceValueMinor = domain.LineValueMinor(variance, item.UnitCostMinor)
			total += session.Items[i].VarianceValueMinor
		}
	}
	session.VarianceValueMinor = total
	return session
}

func (s *Store) CreateOpname(_ context.Context, websiteID, userID, note string) (domain.OpnameSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	session := domain.OpnameSession{
		ID: s.nextID("opn"), WebsiteID: websiteID, Status: "counting",
		Note: note, CreatedBy: userID, CreatedAt: time.Now().UTC(),
	}
	// Snapshot system quantities at session creation as the cutoff.
	for _, product := range s.products {
		if product.WebsiteID != websiteID || !product.TrackStock {
			continue
		}
		balance := s.balances[balanceKey(websiteID, "product", product.ID)]
		session.Items = append(session.Items, domain.OpnameItem{
			ID: s.nextID("oit"), ItemType: "product", ItemID: product.ID,
			SystemQuantityMilli: balance.QuantityMilli, UnitCostMinor: balance.AverageCostMinor,
		})
	}
	for _, material := range s.rawMaterials {
		if material.WebsiteID != websiteID {
			continue
		}
		balance := s.balances[balanceKey(websiteID, "raw_material", material.ID)]
		session.Items = append(session.Items, domain.OpnameItem{
			ID: s.nextID("oit"), ItemType: "raw_material", ItemID: material.ID,
			SystemQuantityMilli: balance.QuantityMilli, UnitCostMinor: balance.AverageCostMinor,
		})
	}
	s.opnameSessions[session.ID] = session
	return s.decorateOpname(session), nil
}

func (s *Store) OpnameSessions(_ context.Context, websiteID string, limit, offset int) ([]domain.OpnameSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureProductionMaps()
	out := []domain.OpnameSession{}
	for _, session := range s.opnameSessions {
		if session.WebsiteID == websiteID {
			out = append(out, s.decorateOpname(session))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) OpnameByID(_ context.Context, websiteID, sessionID string) (domain.OpnameSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureProductionMaps()
	session, ok := s.opnameSessions[sessionID]
	if !ok || session.WebsiteID != websiteID {
		return domain.OpnameSession{}, repository.ErrNotFound
	}
	return s.decorateOpname(session), nil
}

func (s *Store) CountOpname(_ context.Context, websiteID, sessionID string, counts map[string]int64) (domain.OpnameSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureProductionMaps()
	session, ok := s.opnameSessions[sessionID]
	if !ok || session.WebsiteID != websiteID {
		return domain.OpnameSession{}, repository.ErrNotFound
	}
	if session.Status != "counting" {
		return domain.OpnameSession{}, repository.ErrConflict
	}
	for i, item := range session.Items {
		if counted, ok := counts[item.ID]; ok {
			value := counted
			session.Items[i].CountedQuantityMilli = &value
		}
	}
	s.opnameSessions[session.ID] = session
	return s.decorateOpname(session), nil
}

func (s *Store) TransitionOpname(_ context.Context, websiteID, sessionID, userID, action string) (domain.OpnameSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureProductionMaps()
	s.ensureInventoryMaps()
	session, ok := s.opnameSessions[sessionID]
	if !ok || session.WebsiteID != websiteID {
		return domain.OpnameSession{}, repository.ErrNotFound
	}
	switch action {
	case "submit":
		if session.Status != "counting" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		for _, item := range session.Items {
			if item.CountedQuantityMilli == nil {
				return domain.OpnameSession{}, repository.ErrConflict
			}
		}
		session.Status = "submitted"
	case "approve":
		if session.Status != "submitted" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		session.Status = "approved"
		session.ApprovedBy = userID
	case "post":
		if session.Status != "approved" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		// The variance against the cutoff snapshot is applied to the
		// current balance, so sales during counting stay intact.
		varianceValue := int64(0)
		for _, item := range session.Items {
			if item.CountedQuantityMilli == nil {
				continue
			}
			delta := *item.CountedQuantityMilli - item.SystemQuantityMilli
			if delta == 0 {
				continue
			}
			s.applyMovementLocked(websiteID, userID, item.ItemType, item.ItemID, "opname",
				delta, item.UnitCostMinor, "opname", session.ID, session.Note)
			varianceValue += domain.LineValueMinor(delta, item.UnitCostMinor)
		}
		if varianceValue != 0 {
			lines := []domain.JournalLine{}
			if varianceValue > 0 {
				lines = append(lines,
					domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", DebitMinor: varianceValue},
					domain.JournalLine{AccountCode: "5300", AccountName: "Inventory adjustment", CreditMinor: varianceValue})
			} else {
				lines = append(lines,
					domain.JournalLine{AccountCode: "5300", AccountName: "Inventory adjustment", DebitMinor: -varianceValue},
					domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", CreditMinor: -varianceValue})
			}
			s.addJournalLocked(websiteID, userID, "opname", session.ID, "Stock opname adjustment", lines)
		}
		session.Status = "posted"
	case "cancel":
		if session.Status == "posted" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		session.Status = "cancelled"
	default:
		return domain.OpnameSession{}, repository.ErrConflict
	}
	s.opnameSessions[session.ID] = session
	return s.decorateOpname(session), nil
}
