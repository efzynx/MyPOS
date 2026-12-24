package postgres

import (
	"context"
	"errors"
	"sort"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) decorateRecipe(ctx context.Context, queries *db.Queries, row db.Recipe) (domain.Recipe, error) {
	recipe := domain.Recipe{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		ProductID: uuidString(row.ProductID), Version: int(row.Version),
		Status: row.Status, YieldMilli: row.YieldMilli,
		AdditionalCostMinor: row.AdditionalCostMinor, DeductOnSale: row.DeductOnSale,
		Note: row.Note, CreatedAt: row.CreatedAt.Time,
	}
	if product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: row.ProductID, WebsiteID: row.WebsiteID}); err == nil {
		recipe.ProductName = product.Name
		recipe.PriceMinor = product.PriceMinor
	}
	items, err := queries.ListRecipeItems(ctx, row.ID)
	if err != nil {
		return domain.Recipe{}, err
	}
	batchCost := recipe.AdditionalCostMinor
	recipe.Items = make([]domain.RecipeItem, 0, len(items))
	for _, item := range items {
		name, _, _ := r.itemName(ctx, queries, row.WebsiteID, "raw_material", item.RawMaterialID)
		unitCost := int64(0)
		balance, err := queries.GetStockBalance(ctx, db.GetStockBalanceParams{
			WebsiteID: row.WebsiteID, ItemType: "raw_material", ItemID: item.RawMaterialID,
		})
		if err == nil {
			unitCost = balance.AverageCostMinor
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return domain.Recipe{}, err
		}
		lineCost := domain.LineValueMinor(item.QuantityMilli, unitCost)
		batchCost += lineCost
		recipe.Items = append(recipe.Items, domain.RecipeItem{
			ID: uuidString(item.ID), RawMaterialID: uuidString(item.RawMaterialID),
			RawMaterialName: name, QuantityMilli: item.QuantityMilli,
			UnitCostMinor: unitCost, LineCostMinor: lineCost,
		})
	}
	recipe.BatchCostMinor = batchCost
	if recipe.YieldMilli > 0 {
		recipe.UnitCostMinor = batchCost * 1000 / recipe.YieldMilli
	}
	recipe.MarginMinor = recipe.PriceMinor - recipe.UnitCostMinor
	return recipe, nil
}

func (r *Repository) CreateRecipe(ctx context.Context, websiteID, userID string, recipe domain.Recipe, activate bool) (domain.Recipe, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Recipe{}, err
	}
	productUUID, err := parseUUID(recipe.ProductID)
	if err != nil {
		return domain.Recipe{}, err
	}
	userUUID, _ := optionalUUID(userID)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Recipe{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	if _, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: productUUID, WebsiteID: websiteUUID}); err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	for _, item := range recipe.Items {
		materialUUID, err := parseUUID(item.RawMaterialID)
		if err != nil {
			return domain.Recipe{}, err
		}
		if _, _, err := r.itemName(ctx, queries, websiteUUID, "raw_material", materialUUID); err != nil {
			return domain.Recipe{}, err
		}
	}
	version, err := queries.NextRecipeVersion(ctx, db.NextRecipeVersionParams{WebsiteID: websiteUUID, ProductID: productUUID})
	if err != nil {
		return domain.Recipe{}, err
	}
	status := "draft"
	if activate {
		if err := queries.ArchiveActiveRecipes(ctx, db.ArchiveActiveRecipesParams{WebsiteID: websiteUUID, ProductID: productUUID}); err != nil {
			return domain.Recipe{}, err
		}
		status = "active"
	}
	row, err := queries.CreateRecipe(ctx, db.CreateRecipeParams{
		WebsiteID: websiteUUID, ProductID: productUUID, Version: version, Status: status,
		YieldMilli: recipe.YieldMilli, AdditionalCostMinor: recipe.AdditionalCostMinor,
		DeductOnSale: recipe.DeductOnSale, Note: recipe.Note, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	for _, item := range recipe.Items {
		materialUUID, _ := parseUUID(item.RawMaterialID)
		if _, err := queries.CreateRecipeItem(ctx, db.CreateRecipeItemParams{
			RecipeID: row.ID, RawMaterialID: materialUUID, QuantityMilli: item.QuantityMilli,
		}); err != nil {
			return domain.Recipe{}, err
		}
	}
	decorated, err := r.decorateRecipe(ctx, queries, row)
	if err != nil {
		return domain.Recipe{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	return decorated, nil
}

func (r *Repository) Recipes(ctx context.Context, websiteID string, limit, offset int) ([]domain.Recipe, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListRecipes(ctx, db.ListRecipesParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Recipe, 0, len(rows))
	for _, row := range rows {
		decorated, err := r.decorateRecipe(ctx, r.queries, row)
		if err != nil {
			return nil, err
		}
		out = append(out, decorated)
	}
	return out, nil
}

func (r *Repository) RecipeByID(ctx context.Context, websiteID, recipeID string) (domain.Recipe, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Recipe{}, err
	}
	recipeUUID, err := parseUUID(recipeID)
	if err != nil {
		return domain.Recipe{}, err
	}
	row, err := r.queries.GetRecipe(ctx, db.GetRecipeParams{ID: recipeUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	return r.decorateRecipe(ctx, r.queries, row)
}

func (r *Repository) ActivateRecipe(ctx context.Context, websiteID, recipeID string) (domain.Recipe, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Recipe{}, err
	}
	recipeUUID, err := parseUUID(recipeID)
	if err != nil {
		return domain.Recipe{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Recipe{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetRecipe(ctx, db.GetRecipeParams{ID: recipeUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	if err := queries.ArchiveActiveRecipes(ctx, db.ArchiveActiveRecipesParams{WebsiteID: websiteUUID, ProductID: row.ProductID}); err != nil {
		return domain.Recipe{}, err
	}
	if err := queries.UpdateRecipeStatus(ctx, db.UpdateRecipeStatusParams{ID: recipeUUID, Status: "active"}); err != nil {
		return domain.Recipe{}, err
	}
	row.Status = "active"
	decorated, err := r.decorateRecipe(ctx, queries, row)
	if err != nil {
		return domain.Recipe{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Recipe{}, err
	}
	return decorated, nil
}

func production(row db.Production) domain.Production {
	return domain.Production{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		RecipeID: uuidString(row.RecipeID), ProductID: uuidString(row.ProductID),
		BatchesMilli: row.BatchesMilli, PlannedYieldMilli: row.PlannedYieldMilli,
		ActualYieldMilli: row.ActualYieldMilli, WasteMilli: row.WasteMilli,
		IngredientCostMinor: row.IngredientCostMinor, AdditionalCostMinor: row.AdditionalCostMinor,
		WasteCostMinor: row.WasteCostMinor, UnitCostMinor: row.UnitCostMinor,
		IdempotencyKey: row.IdempotencyKey, Note: row.Note, CreatedAt: row.CreatedAt.Time,
	}
}

func (r *Repository) decorateProduction(ctx context.Context, queries *db.Queries, row db.Production) domain.Production {
	value := production(row)
	if product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: row.ProductID, WebsiteID: row.WebsiteID}); err == nil {
		value.ProductName = product.Name
	}
	return value
}

func (r *Repository) RunProduction(ctx context.Context, websiteID, userID, recipeID, idempotencyKey string, batchesMilli, actualYieldMilli, wasteMilli int64, note string) (domain.Production, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Production{}, err
	}
	recipeUUID, err := parseUUID(recipeID)
	if err != nil {
		return domain.Production{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Production{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Production{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	if existing, err := queries.GetProductionByIdempotencyKey(ctx, db.GetProductionByIdempotencyKeyParams{
		WebsiteID: websiteUUID, IdempotencyKey: idempotencyKey,
	}); err == nil {
		value := r.decorateProduction(ctx, queries, existing)
		value.Replayed = true
		return value, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Production{}, err
	}
	recipe, err := queries.GetRecipe(ctx, db.GetRecipeParams{ID: recipeUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Production{}, mapErr(err)
	}
	settingsRow, err := queries.GetWebsiteSettings(ctx, websiteUUID)
	if err != nil {
		return domain.Production{}, mapErr(err)
	}
	items, err := queries.ListRecipeItems(ctx, recipeUUID)
	if err != nil {
		return domain.Production{}, err
	}
	type consumption struct {
		item     db.RecipeItem
		quantity int64
		unitCost int64
	}
	consumptions := []consumption{}
	ingredientCost := int64(0)
	for _, item := range items {
		quantity := item.QuantityMilli * batchesMilli / 1000
		balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
			WebsiteID: websiteUUID, ItemType: "raw_material", ItemID: item.RawMaterialID,
		})
		available := int64(0)
		unitCost := int64(0)
		if err == nil {
			available = balance.QuantityMilli
			unitCost = balance.AverageCostMinor
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return domain.Production{}, err
		}
		if !settingsRow.AllowNegativeStock && available < quantity {
			return domain.Production{}, repository.ErrInsufficientStock
		}
		consumptions = append(consumptions, consumption{item: item, quantity: quantity, unitCost: unitCost})
		ingredientCost += domain.LineValueMinor(quantity, unitCost)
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
	row, err := queries.CreateProduction(ctx, db.CreateProductionParams{
		WebsiteID: websiteUUID, RecipeID: recipeUUID, ProductID: recipe.ProductID,
		BatchesMilli: batchesMilli, PlannedYieldMilli: plannedYield,
		ActualYieldMilli: actualYieldMilli, WasteMilli: wasteMilli,
		IngredientCostMinor: ingredientCost, AdditionalCostMinor: additionalCost,
		WasteCostMinor: wasteCost, UnitCostMinor: unitCost,
		IdempotencyKey: idempotencyKey, Note: note, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.Production{}, mapErr(err)
	}
	for _, entry := range consumptions {
		if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, "raw_material", entry.item.RawMaterialID,
			"production_consume", -entry.quantity, entry.unitCost, "production", uuidString(row.ID), "", pgtype.UUID{}); err != nil {
			return domain.Production{}, err
		}
	}
	if actualYieldMilli > 0 {
		if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, "product", recipe.ProductID,
			"production_output", actualYieldMilli, unitCost, "production", uuidString(row.ID), "", pgtype.UUID{}); err != nil {
			return domain.Production{}, err
		}
	}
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
	if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "production", uuidString(row.ID), "Production run", lines); err != nil {
		return domain.Production{}, err
	}
	value := r.decorateProduction(ctx, queries, row)
	if err := tx.Commit(ctx); err != nil {
		return domain.Production{}, mapErr(err)
	}
	return value, nil
}

func (r *Repository) Productions(ctx context.Context, websiteID string, limit, offset int) ([]domain.Production, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListProductions(ctx, db.ListProductionsParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Production, 0, len(rows))
	for _, row := range rows {
		out = append(out, r.decorateProduction(ctx, r.queries, row))
	}
	return out, nil
}

func (r *Repository) RecordWaste(ctx context.Context, websiteID, userID, itemType, itemID string, quantityMilli int64, reason string) (domain.WasteRecord, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.WasteRecord{}, err
	}
	itemUUID, err := parseUUID(itemID)
	if err != nil {
		return domain.WasteRecord{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.WasteRecord{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.WasteRecord{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	name, _, err := r.itemName(ctx, queries, websiteUUID, itemType, itemUUID)
	if err != nil {
		return domain.WasteRecord{}, err
	}
	settingsRow, err := queries.GetWebsiteSettings(ctx, websiteUUID)
	if err != nil {
		return domain.WasteRecord{}, mapErr(err)
	}
	balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
		WebsiteID: websiteUUID, ItemType: itemType, ItemID: itemUUID,
	})
	available := int64(0)
	unitCost := int64(0)
	if err == nil {
		available = balance.QuantityMilli
		unitCost = balance.AverageCostMinor
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.WasteRecord{}, err
	}
	if !settingsRow.AllowNegativeStock && available < quantityMilli {
		return domain.WasteRecord{}, repository.ErrInsufficientStock
	}
	value := domain.LineValueMinor(quantityMilli, unitCost)
	row, err := queries.CreateWasteRecord(ctx, db.CreateWasteRecordParams{
		WebsiteID: websiteUUID, ItemType: itemType, ItemID: itemUUID,
		QuantityMilli: quantityMilli, ValueMinor: value, Reason: reason, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.WasteRecord{}, err
	}
	if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, itemType, itemUUID,
		"waste", -quantityMilli, unitCost, "waste", uuidString(row.ID), reason, pgtype.UUID{}); err != nil {
		return domain.WasteRecord{}, err
	}
	if value > 0 {
		if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "waste", uuidString(row.ID), "Waste: "+reason,
			[]domain.JournalLine{
				{AccountCode: "5200", AccountName: "Waste expense", DebitMinor: value},
				{AccountCode: "1300", AccountName: "Inventory", CreditMinor: value},
			}); err != nil {
			return domain.WasteRecord{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.WasteRecord{}, err
	}
	return domain.WasteRecord{
		ID: uuidString(row.ID), WebsiteID: websiteID, ItemType: itemType, ItemID: itemID,
		ItemName: name, QuantityMilli: quantityMilli, ValueMinor: value,
		Reason: reason, CreatedAt: row.CreatedAt.Time,
	}, nil
}

func (r *Repository) WasteRecords(ctx context.Context, websiteID string, limit, offset int) ([]domain.WasteRecord, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListWasteRecords(ctx, db.ListWasteRecordsParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.WasteRecord, 0, len(rows))
	for _, row := range rows {
		name, _, _ := r.itemName(ctx, r.queries, websiteUUID, row.ItemType, row.ItemID)
		out = append(out, domain.WasteRecord{
			ID: uuidString(row.ID), WebsiteID: websiteID, ItemType: row.ItemType,
			ItemID: uuidString(row.ItemID), ItemName: name, QuantityMilli: row.QuantityMilli,
			ValueMinor: row.ValueMinor, Reason: row.Reason, CreatedAt: row.CreatedAt.Time,
		})
	}
	return out, nil
}

func (r *Repository) decorateOpname(ctx context.Context, queries *db.Queries, row db.OpnameSession) (domain.OpnameSession, error) {
	session := domain.OpnameSession{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		Status: row.Status, Note: row.Note, CreatedBy: uuidString(row.CreatedBy),
		ApprovedBy: uuidString(row.ApprovedBy), CreatedAt: row.CreatedAt.Time,
	}
	items, err := queries.ListOpnameItems(ctx, row.ID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	total := int64(0)
	session.Items = make([]domain.OpnameItem, 0, len(items))
	for _, item := range items {
		name, _, _ := r.itemName(ctx, queries, row.WebsiteID, item.ItemType, item.ItemID)
		value := domain.OpnameItem{
			ID: uuidString(item.ID), ItemType: item.ItemType, ItemID: uuidString(item.ItemID),
			ItemName: name, SystemQuantityMilli: item.SystemQuantityMilli,
			UnitCostMinor: item.UnitCostMinor,
		}
		if item.CountedQuantityMilli.Valid {
			counted := item.CountedQuantityMilli.Int64
			variance := counted - item.SystemQuantityMilli
			value.CountedQuantityMilli = &counted
			value.VarianceMilli = &variance
			value.VarianceValueMinor = domain.LineValueMinor(variance, item.UnitCostMinor)
			total += value.VarianceValueMinor
		}
		session.Items = append(session.Items, value)
	}
	sort.Slice(session.Items, func(i, j int) bool { return session.Items[i].ItemName < session.Items[j].ItemName })
	session.VarianceValueMinor = total
	return session, nil
}

func (r *Repository) CreateOpname(ctx context.Context, websiteID, userID, note string) (domain.OpnameSession, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	userUUID, _ := optionalUUID(userID)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.CreateOpnameSession(ctx, db.CreateOpnameSessionParams{
		WebsiteID: websiteUUID, Note: note, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.OpnameSession{}, err
	}
	balances, err := r.StockBalances(ctx, websiteID, 0)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	for _, balance := range balances {
		itemUUID, err := parseUUID(balance.ItemID)
		if err != nil {
			continue
		}
		if _, err := queries.CreateOpnameItem(ctx, db.CreateOpnameItemParams{
			SessionID: row.ID, ItemType: balance.ItemType, ItemID: itemUUID,
			SystemQuantityMilli: balance.QuantityMilli, UnitCostMinor: balance.AverageCostMinor,
		}); err != nil {
			return domain.OpnameSession{}, err
		}
	}
	session, err := r.decorateOpname(ctx, queries, row)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.OpnameSession{}, err
	}
	return session, nil
}

func (r *Repository) OpnameSessions(ctx context.Context, websiteID string, limit, offset int) ([]domain.OpnameSession, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListOpnameSessions(ctx, db.ListOpnameSessionsParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.OpnameSession, 0, len(rows))
	for _, row := range rows {
		session, err := r.decorateOpname(ctx, r.queries, row)
		if err != nil {
			return nil, err
		}
		out = append(out, session)
	}
	return out, nil
}

func (r *Repository) OpnameByID(ctx context.Context, websiteID, sessionID string) (domain.OpnameSession, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	sessionUUID, err := parseUUID(sessionID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	row, err := r.queries.GetOpnameSession(ctx, db.GetOpnameSessionParams{ID: sessionUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.OpnameSession{}, mapErr(err)
	}
	return r.decorateOpname(ctx, r.queries, row)
}

func (r *Repository) CountOpname(ctx context.Context, websiteID, sessionID string, counts map[string]int64) (domain.OpnameSession, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	sessionUUID, err := parseUUID(sessionID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetOpnameSessionForUpdate(ctx, db.GetOpnameSessionForUpdateParams{ID: sessionUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.OpnameSession{}, mapErr(err)
	}
	if row.Status != "counting" {
		return domain.OpnameSession{}, repository.ErrConflict
	}
	for itemID, counted := range counts {
		itemUUID, err := parseUUID(itemID)
		if err != nil {
			return domain.OpnameSession{}, err
		}
		if err := queries.UpdateOpnameCount(ctx, db.UpdateOpnameCountParams{
			SessionID: sessionUUID, ID: itemUUID,
			CountedQuantityMilli: pgtype.Int8{Int64: counted, Valid: true},
		}); err != nil {
			return domain.OpnameSession{}, err
		}
	}
	session, err := r.decorateOpname(ctx, queries, row)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.OpnameSession{}, err
	}
	return session, nil
}

func (r *Repository) TransitionOpname(ctx context.Context, websiteID, sessionID, userID, action string) (domain.OpnameSession, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	sessionUUID, err := parseUUID(sessionID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetOpnameSessionForUpdate(ctx, db.GetOpnameSessionForUpdateParams{ID: sessionUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.OpnameSession{}, mapErr(err)
	}
	items, err := queries.ListOpnameItems(ctx, sessionUUID)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	nextStatus := ""
	switch action {
	case "submit":
		if row.Status != "counting" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		for _, item := range items {
			if !item.CountedQuantityMilli.Valid {
				return domain.OpnameSession{}, repository.ErrConflict
			}
		}
		nextStatus = "submitted"
	case "approve":
		if row.Status != "submitted" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		nextStatus = "approved"
	case "post":
		if row.Status != "approved" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		varianceValue := int64(0)
		for _, item := range items {
			if !item.CountedQuantityMilli.Valid {
				continue
			}
			delta := item.CountedQuantityMilli.Int64 - item.SystemQuantityMilli
			if delta == 0 {
				continue
			}
			if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, item.ItemType, item.ItemID,
				"opname", delta, item.UnitCostMinor, "opname", sessionID, row.Note, pgtype.UUID{}); err != nil {
				return domain.OpnameSession{}, err
			}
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
			if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "opname", sessionID, "Stock opname adjustment", lines); err != nil {
				return domain.OpnameSession{}, err
			}
		}
		nextStatus = "posted"
	case "cancel":
		if row.Status == "posted" {
			return domain.OpnameSession{}, repository.ErrConflict
		}
		nextStatus = "cancelled"
	default:
		return domain.OpnameSession{}, repository.ErrConflict
	}
	if err := queries.UpdateOpnameSessionStatus(ctx, db.UpdateOpnameSessionStatusParams{
		ID: sessionUUID, Status: nextStatus, ApprovedBy: userUUID,
	}); err != nil {
		return domain.OpnameSession{}, err
	}
	row.Status = nextStatus
	if nextStatus == "approved" {
		row.ApprovedBy = userUUID
	}
	session, err := r.decorateOpname(ctx, queries, row)
	if err != nil {
		return domain.OpnameSession{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.OpnameSession{}, err
	}
	return session, nil
}
