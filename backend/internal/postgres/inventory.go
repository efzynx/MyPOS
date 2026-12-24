package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) itemName(ctx context.Context, queries *db.Queries, websiteID pgtype.UUID, itemType string, itemID pgtype.UUID) (string, string, error) {
	if itemType == "product" {
		product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: itemID, WebsiteID: websiteID})
		if err != nil {
			return "", "", mapErr(err)
		}
		return product.Name, product.Sku, nil
	}
	material, err := queries.GetRawMaterialByID(ctx, db.GetRawMaterialByIDParams{ID: itemID, WebsiteID: websiteID})
	if err != nil {
		return "", "", mapErr(err)
	}
	return material.Name, material.Sku, nil
}

func (r *Repository) StockBalances(ctx context.Context, websiteID string, lowThresholdMilli int64) ([]domain.StockBalance, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListStockBalances(ctx, websiteUUID)
	if err != nil {
		return nil, err
	}
	out := []domain.StockBalance{}
	seen := map[string]bool{}
	for _, row := range rows {
		name, sku, err := r.itemName(ctx, r.queries, websiteUUID, row.ItemType, row.ItemID)
		if err != nil {
			continue
		}
		seen[row.ItemType+"|"+uuidString(row.ItemID)] = true
		out = append(out, domain.StockBalance{
			WebsiteID: websiteID, ItemType: row.ItemType, ItemID: uuidString(row.ItemID),
			ItemName: name, SKU: sku, QuantityMilli: row.QuantityMilli,
			AverageCostMinor: row.AverageCostMinor,
			ValueMinor:       domain.LineValueMinor(row.QuantityMilli, row.AverageCostMinor),
			LowStock:         row.QuantityMilli <= lowThresholdMilli,
		})
	}
	products, err := r.queries.ListProducts(ctx, db.ListProductsParams{WebsiteID: websiteUUID, Limit: 1000, Offset: 0})
	if err != nil {
		return nil, err
	}
	for _, product := range products {
		if product.TrackStock && !seen["product|"+uuidString(product.ID)] {
			out = append(out, domain.StockBalance{
				WebsiteID: websiteID, ItemType: "product", ItemID: uuidString(product.ID),
				ItemName: product.Name, SKU: product.Sku, LowStock: 0 <= lowThresholdMilli,
			})
		}
	}
	materials, err := r.queries.ListRawMaterials(ctx, db.ListRawMaterialsParams{WebsiteID: websiteUUID, Limit: 1000, Offset: 0})
	if err != nil {
		return nil, err
	}
	for _, material := range materials {
		if !seen["raw_material|"+uuidString(material.ID)] {
			out = append(out, domain.StockBalance{
				WebsiteID: websiteID, ItemType: "raw_material", ItemID: uuidString(material.ID),
				ItemName: material.Name, SKU: material.Sku, LowStock: 0 <= lowThresholdMilli,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ItemName < out[j].ItemName })
	return out, nil
}

func movement(row db.StockMovement) domain.StockMovement {
	return domain.StockMovement{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		ItemType: row.ItemType, ItemID: uuidString(row.ItemID),
		MovementType: row.MovementType, QuantityDeltaMilli: row.QuantityDeltaMilli,
		BalanceBeforeMilli: row.BalanceBeforeMilli, BalanceAfterMilli: row.BalanceAfterMilli,
		UnitCostMinor: row.UnitCostMinor, ValueMinor: row.ValueMinor,
		SourceType: row.SourceType, SourceID: row.SourceID, Reason: row.Reason,
		CreatedBy: uuidString(row.CreatedBy), CreatedAt: row.CreatedAt.Time,
	}
}

func (r *Repository) StockMovements(ctx context.Context, websiteID string, limit, offset int) ([]domain.StockMovement, int, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListStockMovements(ctx, db.ListStockMovementsParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountStockMovements(ctx, websiteUUID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.StockMovement, 0, len(rows))
	for _, row := range rows {
		value := movement(row)
		name, _, err := r.itemName(ctx, r.queries, websiteUUID, row.ItemType, row.ItemID)
		if err == nil {
			value.ItemName = name
		}
		out = append(out, value)
	}
	return out, int(total), nil
}

// applyMovementTx locks the balance row, updates the moving average, and
// appends the immutable movement inside the caller's transaction.
func applyMovementTx(ctx context.Context, queries *db.Queries, websiteID, userID pgtype.UUID, itemType string, itemID pgtype.UUID, movementType string, deltaMilli, unitCostMinor int64, sourceType, sourceID, reason string, batchID pgtype.UUID) (domain.StockMovement, error) {
	balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
		WebsiteID: websiteID, ItemType: itemType, ItemID: itemID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		balance = db.StockBalance{WebsiteID: websiteID, ItemType: itemType, ItemID: itemID}
	} else if err != nil {
		return domain.StockMovement{}, err
	}
	before := balance.QuantityMilli
	average := balance.AverageCostMinor
	if deltaMilli > 0 {
		average = domain.MovingAverageCost(before, average, deltaMilli, unitCostMinor)
	} else if unitCostMinor == 0 {
		unitCostMinor = average
	}
	after := before + deltaMilli
	if _, err := queries.UpsertStockBalance(ctx, db.UpsertStockBalanceParams{
		WebsiteID: websiteID, ItemType: itemType, ItemID: itemID,
		QuantityMilli: after, AverageCostMinor: average,
	}); err != nil {
		return domain.StockMovement{}, err
	}
	row, err := queries.CreateStockMovement(ctx, db.CreateStockMovementParams{
		WebsiteID: websiteID, ItemType: itemType, ItemID: itemID,
		MovementType: movementType, QuantityDeltaMilli: deltaMilli,
		BalanceBeforeMilli: before, BalanceAfterMilli: after,
		UnitCostMinor: unitCostMinor, ValueMinor: domain.LineValueMinor(deltaMilli, unitCostMinor),
		SourceType: sourceType, SourceID: sourceID, BatchID: batchID,
		Reason: reason, CreatedBy: userID,
	})
	if err != nil {
		return domain.StockMovement{}, err
	}
	return movement(row), nil
}

func (r *Repository) AdjustStock(ctx context.Context, websiteID, userID, itemType, itemID string, deltaMilli, unitCostMinor int64, reason string, allowNegative bool) (domain.StockMovement, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.StockMovement{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.StockMovement{}, err
	}
	itemUUID, err := parseUUID(itemID)
	if err != nil {
		return domain.StockMovement{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.StockMovement{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	name, _, err := r.itemName(ctx, queries, websiteUUID, itemType, itemUUID)
	if err != nil {
		return domain.StockMovement{}, err
	}
	if !allowNegative {
		balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
			WebsiteID: websiteUUID, ItemType: itemType, ItemID: itemUUID,
		})
		current := int64(0)
		if err == nil {
			current = balance.QuantityMilli
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return domain.StockMovement{}, err
		}
		if current+deltaMilli < 0 {
			return domain.StockMovement{}, repository.ErrInsufficientStock
		}
	}
	created, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, itemType, itemUUID, "adjustment", deltaMilli, unitCostMinor, "adjustment", "", reason, pgtype.UUID{})
	if err != nil {
		return domain.StockMovement{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.StockMovement{}, err
	}
	created.ItemName = name
	return created, nil
}

func purchase(row db.Purchase) domain.Purchase {
	value := domain.Purchase{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		SupplierID: uuidString(row.SupplierID), Number: row.Number, Status: row.Status,
		OrderedAt: row.OrderedAt.Time, DiscountMinor: row.DiscountMinor,
		TaxMinor: row.TaxMinor, ShippingMinor: row.ShippingMinor,
		SubtotalMinor: row.SubtotalMinor, TotalMinor: row.TotalMinor,
		ReceivedValueMinor: row.ReceivedValueMinor, PaidMinor: row.PaidMinor,
		Note: row.Note, CreatedAt: row.CreatedAt.Time,
	}
	if row.ExpectedAt.Valid {
		expected := row.ExpectedAt.Time
		value.ExpectedAt = &expected
	}
	value.PayableMinor = value.ReceivedValueMinor - value.PaidMinor
	if value.PayableMinor < 0 {
		value.PayableMinor = 0
	}
	return value
}

func (r *Repository) decoratePurchase(ctx context.Context, queries *db.Queries, row db.Purchase) (domain.Purchase, error) {
	value := purchase(row)
	supplier, err := queries.GetSupplierByID(ctx, db.GetSupplierByIDParams{ID: row.SupplierID, WebsiteID: row.WebsiteID})
	if err == nil {
		value.SupplierName = supplier.Name
	}
	items, err := queries.ListPurchaseItems(ctx, row.ID)
	if err != nil {
		return domain.Purchase{}, err
	}
	value.Items = make([]domain.PurchaseItem, 0, len(items))
	for _, item := range items {
		name, _, _ := r.itemName(ctx, queries, row.WebsiteID, item.ItemType, item.ItemID)
		value.Items = append(value.Items, domain.PurchaseItem{
			ID: uuidString(item.ID), PurchaseID: uuidString(item.PurchaseID),
			ItemType: item.ItemType, ItemID: uuidString(item.ItemID), ItemName: name,
			QuantityOrderedMilli:  item.QuantityOrderedMilli,
			QuantityReceivedMilli: item.QuantityReceivedMilli,
			UnitCostMinor:         item.UnitCostMinor,
		})
	}
	return value, nil
}

func (r *Repository) CreatePurchase(ctx context.Context, userID string, value domain.Purchase, items []domain.PurchaseItem) (domain.Purchase, error) {
	websiteUUID, err := parseUUID(value.WebsiteID)
	if err != nil {
		return domain.Purchase{}, err
	}
	supplierUUID, err := parseUUID(value.SupplierID)
	if err != nil {
		return domain.Purchase{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Purchase{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	if _, err := queries.GetSupplierByID(ctx, db.GetSupplierByIDParams{ID: supplierUUID, WebsiteID: websiteUUID}); err != nil {
		return domain.Purchase{}, mapErr(err)
	}
	subtotal := int64(0)
	for _, item := range items {
		itemUUID, err := parseUUID(item.ItemID)
		if err != nil {
			return domain.Purchase{}, err
		}
		if _, _, err := r.itemName(ctx, queries, websiteUUID, item.ItemType, itemUUID); err != nil {
			return domain.Purchase{}, err
		}
		subtotal += domain.LineValueMinor(item.QuantityOrderedMilli, item.UnitCostMinor)
	}
	total := subtotal - value.DiscountMinor + value.TaxMinor + value.ShippingMinor
	if total < 0 {
		total = 0
	}
	status := value.Status
	if status == "" {
		status = "ordered"
	}
	var expected pgtype.Timestamptz
	if value.ExpectedAt != nil {
		expected = pgtype.Timestamptz{Time: *value.ExpectedAt, Valid: true}
	}
	createdBy, _ := optionalUUID(userID)
	row, err := queries.CreatePurchase(ctx, db.CreatePurchaseParams{
		WebsiteID: websiteUUID, SupplierID: supplierUUID, Number: value.Number,
		Status: status, ExpectedAt: expected, DiscountMinor: value.DiscountMinor,
		TaxMinor: value.TaxMinor, ShippingMinor: value.ShippingMinor,
		SubtotalMinor: subtotal, TotalMinor: total, Note: value.Note, CreatedBy: createdBy,
	})
	if err != nil {
		return domain.Purchase{}, mapErr(err)
	}
	for _, item := range items {
		itemUUID, _ := parseUUID(item.ItemID)
		if _, err := queries.CreatePurchaseItem(ctx, db.CreatePurchaseItemParams{
			PurchaseID: row.ID, ItemType: item.ItemType, ItemID: itemUUID,
			QuantityOrderedMilli: item.QuantityOrderedMilli, UnitCostMinor: item.UnitCostMinor,
		}); err != nil {
			return domain.Purchase{}, mapErr(err)
		}
	}
	decorated, err := r.decoratePurchase(ctx, queries, row)
	if err != nil {
		return domain.Purchase{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Purchase{}, mapErr(err)
	}
	return decorated, nil
}

func (r *Repository) Purchases(ctx context.Context, websiteID string, limit, offset int) ([]domain.Purchase, int, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListPurchases(ctx, db.ListPurchasesParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountPurchases(ctx, websiteUUID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Purchase, 0, len(rows))
	for _, row := range rows {
		decorated, err := r.decoratePurchase(ctx, r.queries, row)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, decorated)
	}
	return out, int(total), nil
}

func (r *Repository) PurchaseByID(ctx context.Context, websiteID, purchaseID string) (domain.Purchase, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Purchase{}, err
	}
	purchaseUUID, err := parseUUID(purchaseID)
	if err != nil {
		return domain.Purchase{}, err
	}
	row, err := r.queries.GetPurchase(ctx, db.GetPurchaseParams{ID: purchaseUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Purchase{}, mapErr(err)
	}
	return r.decoratePurchase(ctx, r.queries, row)
}

func addJournalTx(ctx context.Context, queries *db.Queries, websiteID, userID pgtype.UUID, sourceType, sourceID, memo string, lines []domain.JournalLine) error {
	_, err := addJournalTxReturning(ctx, queries, websiteID, userID, sourceType, sourceID, memo, lines)
	return err
}

func addJournalTxReturning(ctx context.Context, queries *db.Queries, websiteID, userID pgtype.UUID, sourceType, sourceID, memo string, lines []domain.JournalLine) (pgtype.UUID, error) {
	entry, err := queries.CreateJournalEntry(ctx, db.CreateJournalEntryParams{
		WebsiteID: websiteID, SourceType: sourceType, SourceID: sourceID,
		Memo: memo, CreatedBy: userID,
	})
	if err != nil {
		return pgtype.UUID{}, err
	}
	for _, line := range lines {
		if err := queries.CreateJournalLine(ctx, db.CreateJournalLineParams{
			JournalEntryID: entry.ID, AccountCode: line.AccountCode,
			AccountName: line.AccountName, DebitMinor: line.DebitMinor,
			CreditMinor: line.CreditMinor,
		}); err != nil {
			return pgtype.UUID{}, err
		}
	}
	return entry.ID, nil
}

func (r *Repository) ReceivePurchase(ctx context.Context, websiteID, purchaseID, userID, idempotencyKey string, items []domain.ReceiveItem) (domain.PurchaseReceipt, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	purchaseUUID, err := parseUUID(purchaseID)
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)

	if existing, err := queries.GetPurchaseReceiptByKey(ctx, db.GetPurchaseReceiptByKeyParams{
		WebsiteID: websiteUUID, IdempotencyKey: idempotencyKey,
	}); err == nil {
		row, err := queries.GetPurchase(ctx, db.GetPurchaseParams{ID: existing.PurchaseID, WebsiteID: websiteUUID})
		if err != nil {
			return domain.PurchaseReceipt{}, mapErr(err)
		}
		decorated, err := r.decoratePurchase(ctx, queries, row)
		if err != nil {
			return domain.PurchaseReceipt{}, err
		}
		return domain.PurchaseReceipt{
			ID: uuidString(existing.ID), PurchaseID: uuidString(existing.PurchaseID),
			ReceivedValueMinor: existing.ReceivedValueMinor, Purchase: decorated, Replayed: true,
		}, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.PurchaseReceipt{}, err
	}

	row, err := queries.GetPurchaseForUpdate(ctx, db.GetPurchaseForUpdateParams{ID: purchaseUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.PurchaseReceipt{}, mapErr(err)
	}
	if row.Status == "cancelled" || row.Status == "received" {
		return domain.PurchaseReceipt{}, repository.ErrConflict
	}
	purchaseItems, err := queries.ListPurchaseItemsForUpdate(ctx, purchaseUUID)
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	byID := map[string]int{}
	for i, item := range purchaseItems {
		byID[uuidString(item.ID)] = i
	}
	for _, receive := range items {
		index, ok := byID[receive.PurchaseItemID]
		if !ok {
			return domain.PurchaseReceipt{}, repository.ErrNotFound
		}
		item := purchaseItems[index]
		if receive.QuantityMilli <= 0 || item.QuantityReceivedMilli+receive.QuantityMilli > item.QuantityOrderedMilli {
			return domain.PurchaseReceipt{}, repository.ErrOverReceive
		}
		if receive.ExpiresAt != "" {
			if _, err := time.Parse("2006-01-02", receive.ExpiresAt); err != nil {
				return domain.PurchaseReceipt{}, repository.ErrConflict
			}
		}
	}
	extra := row.TaxMinor + row.ShippingMinor - row.DiscountMinor
	receivedValue := int64(0)
	for _, receive := range items {
		index := byID[receive.PurchaseItemID]
		item := purchaseItems[index]
		domainItem := domain.PurchaseItem{
			QuantityOrderedMilli: item.QuantityOrderedMilli, UnitCostMinor: item.UnitCostMinor,
		}
		unitCost := domain.AllocatedUnitCost(domainItem, row.SubtotalMinor, extra)
		receivedValue += domain.LineValueMinor(receive.QuantityMilli, unitCost)
		var batchID pgtype.UUID
		if receive.BatchCode != "" || receive.ExpiresAt != "" {
			var expires pgtype.Date
			if receive.ExpiresAt != "" {
				parsed, _ := time.Parse("2006-01-02", receive.ExpiresAt)
				expires = pgtype.Date{Time: parsed, Valid: true}
			}
			batch, err := queries.CreateStockBatch(ctx, db.CreateStockBatchParams{
				WebsiteID: websiteUUID, ItemType: item.ItemType, ItemID: item.ItemID,
				BatchCode: receive.BatchCode, ExpiresAt: expires, QuantityMilli: receive.QuantityMilli,
			})
			if err != nil {
				return domain.PurchaseReceipt{}, err
			}
			batchID = batch.ID
		}
		if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, item.ItemType, item.ItemID,
			"purchase_receipt", receive.QuantityMilli, unitCost, "purchase", purchaseID, "", batchID); err != nil {
			return domain.PurchaseReceipt{}, err
		}
		purchaseItems[index].QuantityReceivedMilli += receive.QuantityMilli
		if err := queries.UpdatePurchaseItemReceived(ctx, db.UpdatePurchaseItemReceivedParams{
			ID: item.ID, QuantityReceivedMilli: purchaseItems[index].QuantityReceivedMilli,
		}); err != nil {
			return domain.PurchaseReceipt{}, err
		}
	}
	fullyReceived := true
	anyReceived := false
	for _, item := range purchaseItems {
		if item.QuantityReceivedMilli < item.QuantityOrderedMilli {
			fullyReceived = false
		}
		if item.QuantityReceivedMilli > 0 {
			anyReceived = true
		}
	}
	status := row.Status
	if fullyReceived {
		status = "received"
	} else if anyReceived {
		status = "partially_received"
	}
	newReceivedValue := row.ReceivedValueMinor + receivedValue
	if err := queries.UpdatePurchaseTotals(ctx, db.UpdatePurchaseTotalsParams{
		ID: purchaseUUID, Status: status, ReceivedValueMinor: newReceivedValue, PaidMinor: row.PaidMinor,
	}); err != nil {
		return domain.PurchaseReceipt{}, err
	}
	receipt, err := queries.CreatePurchaseReceipt(ctx, db.CreatePurchaseReceiptParams{
		WebsiteID: websiteUUID, PurchaseID: purchaseUUID, IdempotencyKey: idempotencyKey,
		ReceivedValueMinor: receivedValue, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.PurchaseReceipt{}, mapErr(err)
	}
	if receivedValue > 0 {
		if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "purchase_receipt", uuidString(receipt.ID),
			fmt.Sprintf("Purchase %s received", row.Number),
			[]domain.JournalLine{
				{AccountCode: "1300", AccountName: "Inventory", DebitMinor: receivedValue},
				{AccountCode: "2100", AccountName: "Accounts payable", CreditMinor: receivedValue},
			}); err != nil {
			return domain.PurchaseReceipt{}, err
		}
	}
	updatedRow, err := queries.GetPurchase(ctx, db.GetPurchaseParams{ID: purchaseUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	decorated, err := r.decoratePurchase(ctx, queries, updatedRow)
	if err != nil {
		return domain.PurchaseReceipt{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.PurchaseReceipt{}, mapErr(err)
	}
	return domain.PurchaseReceipt{
		ID: uuidString(receipt.ID), PurchaseID: purchaseID,
		ReceivedValueMinor: receivedValue, Purchase: decorated,
	}, nil
}

func (r *Repository) RecordPurchasePayment(ctx context.Context, websiteID, purchaseID, userID, paymentMethodID string, amountMinor int64, note string) (domain.PurchasePayment, domain.Purchase, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	purchaseUUID, err := parseUUID(purchaseID)
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	methodUUID, err := optionalUUID(paymentMethodID)
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetPurchaseForUpdate(ctx, db.GetPurchaseForUpdateParams{ID: purchaseUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, mapErr(err)
	}
	if amountMinor <= 0 || row.PaidMinor+amountMinor > row.TotalMinor {
		return domain.PurchasePayment{}, domain.Purchase{}, repository.ErrOverpay
	}
	payment, err := queries.CreatePurchasePayment(ctx, db.CreatePurchasePaymentParams{
		WebsiteID: websiteUUID, PurchaseID: purchaseUUID, PaymentMethodID: methodUUID,
		AmountMinor: amountMinor, Note: note, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, mapErr(err)
	}
	if err := queries.UpdatePurchaseTotals(ctx, db.UpdatePurchaseTotalsParams{
		ID: purchaseUUID, Status: row.Status, ReceivedValueMinor: row.ReceivedValueMinor,
		PaidMinor: row.PaidMinor + amountMinor,
	}); err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "purchase_payment", uuidString(payment.ID),
		fmt.Sprintf("Purchase %s payment", row.Number),
		[]domain.JournalLine{
			{AccountCode: "2100", AccountName: "Accounts payable", DebitMinor: amountMinor},
			{AccountCode: "1100", AccountName: "Cash", CreditMinor: amountMinor},
		}); err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	updatedRow, err := queries.GetPurchase(ctx, db.GetPurchaseParams{ID: purchaseUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	decorated, err := r.decoratePurchase(ctx, queries, updatedRow)
	if err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.PurchasePayment{}, domain.Purchase{}, mapErr(err)
	}
	return domain.PurchasePayment{
		ID: uuidString(payment.ID), PurchaseID: purchaseID,
		PaymentMethodID: uuidString(payment.PaymentMethodID),
		AmountMinor:     payment.AmountMinor, Note: payment.Note,
		CreatedAt: payment.CreatedAt.Time,
	}, decorated, nil
}

func (r *Repository) PurchasePayments(ctx context.Context, websiteID, purchaseID string) ([]domain.PurchasePayment, error) {
	if _, err := r.PurchaseByID(ctx, websiteID, purchaseID); err != nil {
		return nil, err
	}
	purchaseUUID, _ := parseUUID(purchaseID)
	rows, err := r.queries.ListPurchasePayments(ctx, purchaseUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PurchasePayment, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.PurchasePayment{
			ID: uuidString(row.ID), PurchaseID: purchaseID,
			PaymentMethodID: uuidString(row.PaymentMethodID),
			AmountMinor:     row.AmountMinor, Note: row.Note, CreatedAt: row.CreatedAt.Time,
		})
	}
	return out, nil
}

func (r *Repository) InventorySummary(ctx context.Context, websiteID string, lowThresholdMilli int64) (domain.InventorySummary, error) {
	balances, err := r.StockBalances(ctx, websiteID, lowThresholdMilli)
	if err != nil {
		return domain.InventorySummary{}, err
	}
	movements, _, err := r.StockMovements(ctx, websiteID, 10, 0)
	if err != nil {
		return domain.InventorySummary{}, err
	}
	summary := domain.InventorySummary{RecentMovements: movements, LowStockItems: []domain.StockBalance{}, ExpiringBatches: []domain.StockBatch{}}
	for _, balance := range balances {
		summary.TotalValueMinor += balance.ValueMinor
		if balance.QuantityMilli <= 0 {
			summary.OutOfStockCount++
		} else if balance.LowStock {
			summary.LowStockCount++
			summary.LowStockItems = append(summary.LowStockItems, balance)
		}
	}
	purchases, _, err := r.Purchases(ctx, websiteID, 1000, 0)
	if err != nil {
		return domain.InventorySummary{}, err
	}
	for _, value := range purchases {
		if value.Status == "ordered" || value.Status == "partially_received" {
			summary.PendingPurchases++
		}
		summary.PayableMinor += value.PayableMinor
	}
	websiteUUID, _ := parseUUID(websiteID)
	batches, err := r.queries.ListExpiringBatches(ctx, db.ListExpiringBatchesParams{WebsiteID: websiteUUID, Limit: 10})
	if err != nil {
		return domain.InventorySummary{}, err
	}
	for _, batch := range batches {
		expires := ""
		if batch.ExpiresAt.Valid {
			expires = batch.ExpiresAt.Time.Format("2006-01-02")
		}
		summary.ExpiringBatches = append(summary.ExpiringBatches, domain.StockBatch{
			ID: uuidString(batch.ID), WebsiteID: websiteID, ItemType: batch.ItemType,
			ItemID: uuidString(batch.ItemID), BatchCode: batch.BatchCode,
			ExpiresAt: expires, QuantityMilli: batch.QuantityMilli,
		})
	}
	return summary, nil
}

func (r *Repository) JournalEntries(ctx context.Context, websiteID string, limit, offset int) ([]domain.JournalEntry, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListJournalEntries(ctx, db.ListJournalEntriesParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.JournalEntry, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	lines, err := r.queries.ListJournalLines(ctx, ids)
	if err != nil {
		return nil, err
	}
	linesByEntry := map[string][]domain.JournalLine{}
	for _, line := range lines {
		key := uuidString(line.JournalEntryID)
		linesByEntry[key] = append(linesByEntry[key], domain.JournalLine{
			AccountCode: line.AccountCode, AccountName: line.AccountName,
			DebitMinor: line.DebitMinor, CreditMinor: line.CreditMinor,
		})
	}
	for _, row := range rows {
		out = append(out, domain.JournalEntry{
			ID: uuidString(row.ID), WebsiteID: websiteID, SourceType: row.SourceType,
			SourceID: row.SourceID, Memo: row.Memo, Lines: linesByEntry[uuidString(row.ID)],
			CreatedAt: row.CreatedAt.Time,
		})
	}
	return out, nil
}
