package store

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (s *Store) ensureInventoryMaps() {
	if s.balances == nil {
		s.balances = map[string]domain.StockBalance{}
	}
	if s.purchases == nil {
		s.purchases = map[string]domain.Purchase{}
	}
	if s.receipts == nil {
		s.receipts = map[string]domain.PurchaseReceipt{}
	}
}

func balanceKey(websiteID, itemType, itemID string) string {
	return websiteID + "|" + itemType + "|" + itemID
}

func (s *Store) itemName(websiteID, itemType, itemID string) (string, string, bool) {
	if itemType == "product" {
		product, ok := s.products[itemID]
		if ok && product.WebsiteID == websiteID {
			return product.Name, product.SKU, true
		}
		return "", "", false
	}
	material, ok := s.rawMaterials[itemID]
	if ok && material.WebsiteID == websiteID {
		return material.Name, material.SKU, true
	}
	return "", "", false
}

func (s *Store) decorateBalance(balance domain.StockBalance, lowThresholdMilli int64) domain.StockBalance {
	name, sku, _ := s.itemName(balance.WebsiteID, balance.ItemType, balance.ItemID)
	balance.ItemName = name
	balance.SKU = sku
	balance.ValueMinor = domain.LineValueMinor(balance.QuantityMilli, balance.AverageCostMinor)
	balance.LowStock = balance.QuantityMilli <= lowThresholdMilli
	return balance
}

func (s *Store) StockBalances(_ context.Context, websiteID string, lowThresholdMilli int64) ([]domain.StockBalance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureInventoryMaps()
	out := []domain.StockBalance{}
	seen := map[string]bool{}
	for _, balance := range s.balances {
		if balance.WebsiteID != websiteID {
			continue
		}
		seen[balanceKey(balance.WebsiteID, balance.ItemType, balance.ItemID)] = true
		out = append(out, s.decorateBalance(balance, lowThresholdMilli))
	}
	// Items without movements yet still show with zero stock.
	for _, product := range s.products {
		if product.WebsiteID == websiteID && product.TrackStock && !seen[balanceKey(websiteID, "product", product.ID)] {
			out = append(out, s.decorateBalance(domain.StockBalance{WebsiteID: websiteID, ItemType: "product", ItemID: product.ID}, lowThresholdMilli))
		}
	}
	for _, material := range s.rawMaterials {
		if material.WebsiteID == websiteID && !seen[balanceKey(websiteID, "raw_material", material.ID)] {
			out = append(out, s.decorateBalance(domain.StockBalance{WebsiteID: websiteID, ItemType: "raw_material", ItemID: material.ID}, lowThresholdMilli))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ItemName < out[j].ItemName })
	return out, nil
}

func (s *Store) StockMovements(_ context.Context, websiteID string, limit, offset int) ([]domain.StockMovement, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.StockMovement{}
	for _, movement := range s.movements {
		if movement.WebsiteID == websiteID {
			name, _, _ := s.itemName(websiteID, movement.ItemType, movement.ItemID)
			movement.ItemName = name
			out = append(out, movement)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) applyMovementLocked(websiteID, userID, itemType, itemID, movementType string, deltaMilli, unitCostMinor int64, sourceType, sourceID, reason string) domain.StockMovement {
	s.ensureInventoryMaps()
	key := balanceKey(websiteID, itemType, itemID)
	balance := s.balances[key]
	balance.WebsiteID = websiteID
	balance.ItemType = itemType
	balance.ItemID = itemID
	before := balance.QuantityMilli
	if deltaMilli > 0 {
		balance.AverageCostMinor = domain.MovingAverageCost(before, balance.AverageCostMinor, deltaMilli, unitCostMinor)
	} else if unitCostMinor == 0 {
		unitCostMinor = balance.AverageCostMinor
	}
	balance.QuantityMilli = before + deltaMilli
	s.balances[key] = balance
	movement := domain.StockMovement{
		ID: s.nextID("mov"), WebsiteID: websiteID, ItemType: itemType, ItemID: itemID,
		MovementType: movementType, QuantityDeltaMilli: deltaMilli,
		BalanceBeforeMilli: before, BalanceAfterMilli: balance.QuantityMilli,
		UnitCostMinor: unitCostMinor, ValueMinor: domain.LineValueMinor(deltaMilli, unitCostMinor),
		SourceType: sourceType, SourceID: sourceID, Reason: reason,
		CreatedBy: userID, CreatedAt: time.Now().UTC(),
	}
	s.movements = append(s.movements, movement)
	return movement
}

func (s *Store) AdjustStock(_ context.Context, websiteID, userID, itemType, itemID string, deltaMilli, unitCostMinor int64, reason string, allowNegative bool) (domain.StockMovement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	if _, _, ok := s.itemName(websiteID, itemType, itemID); !ok {
		return domain.StockMovement{}, repository.ErrNotFound
	}
	balance := s.balances[balanceKey(websiteID, itemType, itemID)]
	if !allowNegative && balance.QuantityMilli+deltaMilli < 0 {
		return domain.StockMovement{}, repository.ErrInsufficientStock
	}
	movement := s.applyMovementLocked(websiteID, userID, itemType, itemID, "adjustment", deltaMilli, unitCostMinor, "adjustment", "", reason)
	name, _, _ := s.itemName(websiteID, itemType, itemID)
	movement.ItemName = name
	return movement, nil
}

func (s *Store) decoratePurchase(purchase domain.Purchase) domain.Purchase {
	if supplier, ok := s.suppliers[purchase.SupplierID]; ok {
		purchase.SupplierName = supplier.Name
	}
	purchase.PayableMinor = purchase.ReceivedValueMinor - purchase.PaidMinor
	if purchase.PayableMinor < 0 {
		purchase.PayableMinor = 0
	}
	for i, item := range purchase.Items {
		name, _, _ := s.itemName(purchase.WebsiteID, item.ItemType, item.ItemID)
		purchase.Items[i].ItemName = name
	}
	return purchase
}

func (s *Store) CreatePurchase(_ context.Context, _ string, purchase domain.Purchase, items []domain.PurchaseItem) (domain.Purchase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	supplier, ok := s.suppliers[purchase.SupplierID]
	if !ok || supplier.WebsiteID != purchase.WebsiteID {
		return domain.Purchase{}, repository.ErrNotFound
	}
	for _, existing := range s.purchases {
		if existing.WebsiteID == purchase.WebsiteID && existing.Number == purchase.Number {
			return domain.Purchase{}, repository.ErrConflict
		}
	}
	subtotal := int64(0)
	for i, item := range items {
		if _, _, ok := s.itemName(purchase.WebsiteID, item.ItemType, item.ItemID); !ok {
			return domain.Purchase{}, repository.ErrNotFound
		}
		items[i].ID = s.nextID("pit")
		subtotal += domain.LineValueMinor(item.QuantityOrderedMilli, item.UnitCostMinor)
	}
	purchase.ID = s.nextID("pur")
	purchase.SubtotalMinor = subtotal
	purchase.TotalMinor = subtotal - purchase.DiscountMinor + purchase.TaxMinor + purchase.ShippingMinor
	if purchase.TotalMinor < 0 {
		purchase.TotalMinor = 0
	}
	if purchase.Status == "" {
		purchase.Status = "ordered"
	}
	purchase.OrderedAt = time.Now().UTC()
	purchase.CreatedAt = purchase.OrderedAt
	for i := range items {
		items[i].PurchaseID = purchase.ID
	}
	purchase.Items = items
	s.purchases[purchase.ID] = purchase
	return s.decoratePurchase(purchase), nil
}

func (s *Store) Purchases(_ context.Context, websiteID string, limit, offset int) ([]domain.Purchase, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureInventoryMaps()
	out := []domain.Purchase{}
	for _, purchase := range s.purchases {
		if purchase.WebsiteID == websiteID {
			out = append(out, s.decoratePurchase(purchase))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) PurchaseByID(_ context.Context, websiteID, purchaseID string) (domain.Purchase, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureInventoryMaps()
	purchase, ok := s.purchases[purchaseID]
	if !ok || purchase.WebsiteID != websiteID {
		return domain.Purchase{}, repository.ErrNotFound
	}
	return s.decoratePurchase(purchase), nil
}

func (s *Store) addJournalLocked(websiteID, userID, sourceType, sourceID, memo string, lines []domain.JournalLine) {
	s.journals = append(s.journals, domain.JournalEntry{
		ID: s.nextID("jrn"), WebsiteID: websiteID, SourceType: sourceType,
		SourceID: sourceID, Memo: memo, Lines: lines, CreatedAt: time.Now().UTC(),
	})
}

func (s *Store) ReceivePurchase(_ context.Context, websiteID, purchaseID, userID, idempotencyKey string, items []domain.ReceiveItem) (domain.PurchaseReceipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	if receipt, ok := s.receipts[websiteID+"|"+idempotencyKey]; ok {
		receipt.Replayed = true
		receipt.Purchase = s.decoratePurchase(s.purchases[receipt.PurchaseID])
		return receipt, nil
	}
	purchase, ok := s.purchases[purchaseID]
	if !ok || purchase.WebsiteID != websiteID {
		return domain.PurchaseReceipt{}, repository.ErrNotFound
	}
	if purchase.Status == "cancelled" || purchase.Status == "received" {
		return domain.PurchaseReceipt{}, repository.ErrConflict
	}
	byID := map[string]int{}
	for i, item := range purchase.Items {
		byID[item.ID] = i
	}
	// Validate everything before changing stock.
	for _, receive := range items {
		index, ok := byID[receive.PurchaseItemID]
		if !ok {
			return domain.PurchaseReceipt{}, repository.ErrNotFound
		}
		item := purchase.Items[index]
		if receive.QuantityMilli <= 0 || item.QuantityReceivedMilli+receive.QuantityMilli > item.QuantityOrderedMilli {
			return domain.PurchaseReceipt{}, repository.ErrOverReceive
		}
	}
	extra := purchase.TaxMinor + purchase.ShippingMinor - purchase.DiscountMinor
	receivedValue := int64(0)
	for _, receive := range items {
		index := byID[receive.PurchaseItemID]
		item := purchase.Items[index]
		unitCost := domain.AllocatedUnitCost(item, purchase.SubtotalMinor, extra)
		receivedValue += domain.LineValueMinor(receive.QuantityMilli, unitCost)
		s.applyMovementLocked(websiteID, userID, item.ItemType, item.ItemID, "purchase_receipt", receive.QuantityMilli, unitCost, "purchase", purchase.ID, "")
		if receive.BatchCode != "" || receive.ExpiresAt != "" {
			s.batches = append(s.batches, domain.StockBatch{
				ID: s.nextID("bat"), WebsiteID: websiteID, ItemType: item.ItemType,
				ItemID: item.ItemID, BatchCode: receive.BatchCode, ExpiresAt: receive.ExpiresAt,
				QuantityMilli: receive.QuantityMilli,
			})
		}
		purchase.Items[index].QuantityReceivedMilli += receive.QuantityMilli
	}
	purchase.ReceivedValueMinor += receivedValue
	fullyReceived := true
	anyReceived := false
	for _, item := range purchase.Items {
		if item.QuantityReceivedMilli < item.QuantityOrderedMilli {
			fullyReceived = false
		}
		if item.QuantityReceivedMilli > 0 {
			anyReceived = true
		}
	}
	if fullyReceived {
		purchase.Status = "received"
	} else if anyReceived {
		purchase.Status = "partially_received"
	}
	s.purchases[purchase.ID] = purchase
	receipt := domain.PurchaseReceipt{
		ID: s.nextID("rcp"), PurchaseID: purchase.ID, ReceivedValueMinor: receivedValue,
	}
	s.receipts[websiteID+"|"+idempotencyKey] = receipt
	if receivedValue > 0 {
		s.addJournalLocked(websiteID, userID, "purchase_receipt", receipt.ID,
			fmt.Sprintf("Purchase %s received", purchase.Number),
			[]domain.JournalLine{
				{AccountCode: "1300", AccountName: "Inventory", DebitMinor: receivedValue},
				{AccountCode: "2100", AccountName: "Accounts payable", CreditMinor: receivedValue},
			})
	}
	receipt.Purchase = s.decoratePurchase(purchase)
	return receipt, nil
}

func (s *Store) RecordPurchasePayment(_ context.Context, websiteID, purchaseID, userID, paymentMethodID string, amountMinor int64, note string) (domain.PurchasePayment, domain.Purchase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	purchase, ok := s.purchases[purchaseID]
	if !ok || purchase.WebsiteID != websiteID {
		return domain.PurchasePayment{}, domain.Purchase{}, repository.ErrNotFound
	}
	if amountMinor <= 0 || purchase.PaidMinor+amountMinor > purchase.TotalMinor {
		return domain.PurchasePayment{}, domain.Purchase{}, repository.ErrOverpay
	}
	payment := domain.PurchasePayment{
		ID: s.nextID("pay"), PurchaseID: purchaseID, PaymentMethodID: paymentMethodID,
		AmountMinor: amountMinor, Note: note, CreatedAt: time.Now().UTC(),
	}
	s.purchasePayments = append(s.purchasePayments, payment)
	purchase.PaidMinor += amountMinor
	s.purchases[purchase.ID] = purchase
	s.addJournalLocked(websiteID, userID, "purchase_payment", payment.ID,
		fmt.Sprintf("Purchase %s payment", purchase.Number),
		[]domain.JournalLine{
			{AccountCode: "2100", AccountName: "Accounts payable", DebitMinor: amountMinor},
			{AccountCode: "1100", AccountName: "Cash", CreditMinor: amountMinor},
		})
	return payment, s.decoratePurchase(purchase), nil
}

func (s *Store) PurchasePayments(_ context.Context, websiteID, purchaseID string) ([]domain.PurchasePayment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureInventoryMaps()
	purchase, ok := s.purchases[purchaseID]
	if !ok || purchase.WebsiteID != websiteID {
		return nil, repository.ErrNotFound
	}
	out := []domain.PurchasePayment{}
	for _, payment := range s.purchasePayments {
		if payment.PurchaseID == purchaseID {
			out = append(out, payment)
		}
	}
	return out, nil
}

func (s *Store) InventorySummary(ctx context.Context, websiteID string, lowThresholdMilli int64) (domain.InventorySummary, error) {
	balances, err := s.StockBalances(ctx, websiteID, lowThresholdMilli)
	if err != nil {
		return domain.InventorySummary{}, err
	}
	movements, _, err := s.StockMovements(ctx, websiteID, 10, 0)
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
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureInventoryMaps()
	for _, purchase := range s.purchases {
		if purchase.WebsiteID != websiteID {
			continue
		}
		if purchase.Status == "ordered" || purchase.Status == "partially_received" {
			summary.PendingPurchases++
		}
		if payable := purchase.ReceivedValueMinor - purchase.PaidMinor; payable > 0 {
			summary.PayableMinor += payable
		}
	}
	for _, batch := range s.batches {
		if batch.WebsiteID == websiteID && batch.ExpiresAt != "" && batch.QuantityMilli > 0 {
			summary.ExpiringBatches = append(summary.ExpiringBatches, batch)
		}
	}
	sort.Slice(summary.ExpiringBatches, func(i, j int) bool {
		return summary.ExpiringBatches[i].ExpiresAt < summary.ExpiringBatches[j].ExpiresAt
	})
	if len(summary.ExpiringBatches) > 10 {
		summary.ExpiringBatches = summary.ExpiringBatches[:10]
	}
	return summary, nil
}

func (s *Store) JournalEntries(_ context.Context, websiteID string, limit, offset int) ([]domain.JournalEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.JournalEntry{}
	for _, entry := range s.journals {
		if entry.WebsiteID == websiteID {
			out = append(out, entry)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}
