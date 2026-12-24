package store

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (s *Store) ensurePOSMaps() {
	if s.shifts == nil {
		s.shifts = map[string]domain.Shift{}
	}
	if s.sales == nil {
		s.sales = map[string]domain.Sale{}
	}
	if s.sequences == nil {
		s.sequences = map[string]int64{}
	}
}

func (s *Store) Catalog(_ context.Context, websiteID string) ([]domain.CatalogItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensureInventoryMaps()
	out := []domain.CatalogItem{}
	for _, product := range s.products {
		if product.WebsiteID != websiteID || !product.Active {
			continue
		}
		balance := s.balances[balanceKey(websiteID, "product", product.ID)]
		out = append(out, domain.CatalogItem{
			ProductID: product.ID, SKU: product.SKU, Name: product.Name,
			CategoryID: product.CategoryID, PriceMinor: product.PriceMinor,
			TrackStock: product.TrackStock, AvailableMilli: balance.QuantityMilli,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *Store) decorateShift(shift domain.Shift) domain.Shift {
	if user, ok := s.users[shift.UserID]; ok {
		shift.UserName = user.Name
	}
	shift.CashSalesMinor = 0
	shift.NonCashSalesMinor = 0
	shift.CashRefundsMinor = 0
	for _, sale := range s.sales {
		if sale.ShiftID != shift.ID || sale.Status == "voided" {
			continue
		}
		for _, payment := range sale.Payments {
			if payment.Kind == "cash" {
				shift.CashSalesMinor += payment.AmountMinor
			} else {
				shift.NonCashSalesMinor += payment.AmountMinor
			}
		}
	}
	for _, movement := range s.shiftMovements {
		if movement.shiftID != shift.ID {
			continue
		}
		if movement.movementType == "cash_in" {
			shift.CashInMinor += movement.amountMinor
		} else {
			shift.CashOutMinor += movement.amountMinor
		}
	}
	for _, saleReturn := range s.saleReturns {
		if saleReturn.shiftID == shift.ID && saleReturn.refundKind == "cash" {
			shift.CashRefundsMinor += saleReturn.refundMinor
		}
	}
	shift.ExpectedCashMinor = shift.OpeningCashMinor + shift.CashSalesMinor -
		shift.CashRefundsMinor + shift.CashInMinor - shift.CashOutMinor
	return shift
}

func (s *Store) OpenShift(_ context.Context, websiteID, userID string, openingCashMinor int64) (domain.Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePOSMaps()
	for _, shift := range s.shifts {
		if shift.WebsiteID == websiteID && shift.UserID == userID && shift.Status == "open" {
			return domain.Shift{}, repository.ErrShiftAlreadyOpen
		}
	}
	shift := domain.Shift{
		ID: s.nextID("shf"), WebsiteID: websiteID, UserID: userID, Status: "open",
		OpeningCashMinor: openingCashMinor, OpenedAt: time.Now().UTC(),
	}
	s.shifts[shift.ID] = shift
	return s.decorateShift(shift), nil
}

func (s *Store) CurrentShift(_ context.Context, websiteID, userID string) (domain.Shift, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensurePOSMaps()
	for _, shift := range s.shifts {
		if shift.WebsiteID == websiteID && shift.UserID == userID && shift.Status == "open" {
			return s.decorateShift(shift), nil
		}
	}
	return domain.Shift{}, repository.ErrNotFound
}

func (s *Store) Shifts(_ context.Context, websiteID string, limit, offset int) ([]domain.Shift, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensurePOSMaps()
	out := []domain.Shift{}
	for _, shift := range s.shifts {
		if shift.WebsiteID == websiteID {
			out = append(out, s.decorateShift(shift))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OpenedAt.After(out[j].OpenedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) ShiftCashMovement(_ context.Context, websiteID, shiftID, userID, movementType string, amountMinor int64, reason string) (domain.Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePOSMaps()
	shift, ok := s.shifts[shiftID]
	if !ok || shift.WebsiteID != websiteID {
		return domain.Shift{}, repository.ErrNotFound
	}
	if shift.Status != "open" {
		return domain.Shift{}, repository.ErrConflict
	}
	s.shiftMovements = append(s.shiftMovements, shiftMovement{
		shiftID: shiftID, movementType: movementType, amountMinor: amountMinor, reason: reason,
	})
	return s.decorateShift(shift), nil
}

func (s *Store) CloseShift(_ context.Context, websiteID, shiftID, userID string, countedCashMinor int64, note string) (domain.Shift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePOSMaps()
	shift, ok := s.shifts[shiftID]
	if !ok || shift.WebsiteID != websiteID {
		return domain.Shift{}, repository.ErrNotFound
	}
	if shift.Status != "open" {
		return domain.Shift{}, repository.ErrConflict
	}
	decorated := s.decorateShift(shift)
	variance := countedCashMinor - decorated.ExpectedCashMinor
	if variance != 0 && strings.TrimSpace(note) == "" {
		return domain.Shift{}, repository.ErrVarianceNoteRequired
	}
	now := time.Now().UTC()
	shift.Status = "closed"
	shift.CountedCashMinor = &countedCashMinor
	shift.ExpectedCashMinor = decorated.ExpectedCashMinor
	shift.VarianceMinor = &variance
	shift.Note = note
	shift.ClosedAt = &now
	s.shifts[shift.ID] = shift
	return s.decorateShift(shift), nil
}

func formatSaleNumber(format string, now time.Time, sequence int64) string {
	number := format
	number = strings.ReplaceAll(number, "{yyyy}", fmt.Sprintf("%04d", now.Year()))
	number = strings.ReplaceAll(number, "{mm}", fmt.Sprintf("%02d", int(now.Month())))
	number = strings.ReplaceAll(number, "{dd}", fmt.Sprintf("%02d", now.Day()))
	number = strings.ReplaceAll(number, "{seq:5}", fmt.Sprintf("%05d", sequence))
	number = strings.ReplaceAll(number, "{seq}", fmt.Sprintf("%d", sequence))
	return number
}

func (s *Store) Checkout(_ context.Context, websiteID, userID, idempotencyKey, customerName, dueDate string, items []domain.CheckoutItem, payments []domain.CheckoutPayment, discountMinor int64) (domain.Sale, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePOSMaps()
	s.ensureInventoryMaps()
	for _, sale := range s.sales {
		if sale.WebsiteID == websiteID && sale.IdempotencyKey == idempotencyKey {
			sale.Replayed = true
			return s.decorateSale(sale), nil
		}
	}
	settings := s.settings[websiteID]
	shiftID := ""
	for _, shift := range s.shifts {
		if shift.WebsiteID == websiteID && shift.UserID == userID && shift.Status == "open" {
			shiftID = shift.ID
		}
	}
	if settings.RequireShift && shiftID == "" {
		return domain.Sale{}, repository.ErrShiftRequired
	}
	// Validate products, stock, and payments before changing anything.
	type line struct {
		product domain.Product
		item    domain.CheckoutItem
	}
	lines := []line{}
	subtotal := int64(0)
	cogs := int64(0)
	needed := map[string]int64{}
	for _, item := range items {
		product, ok := s.products[item.ProductID]
		if !ok || product.WebsiteID != websiteID {
			return domain.Sale{}, repository.ErrNotFound
		}
		if !product.Active {
			return domain.Sale{}, repository.ErrInactiveProduct
		}
		needed[product.ID] += item.QuantityMilli
		subtotal += domain.LineValueMinor(item.QuantityMilli, product.PriceMinor)
		lines = append(lines, line{product: product, item: item})
	}
	if discountMinor < 0 || discountMinor > subtotal {
		return domain.Sale{}, repository.ErrPaymentMismatch
	}
	for productID, quantity := range needed {
		product := s.products[productID]
		if recipe, ok := s.activeRecipeLocked(websiteID, productID); ok && recipe.DeductOnSale {
			if settings.AllowNegativeStock {
				continue
			}
			for _, ingredient := range recipe.Items {
				required := ingredient.QuantityMilli * quantity / recipe.YieldMilli
				balance := s.balances[balanceKey(websiteID, "raw_material", ingredient.RawMaterialID)]
				if balance.QuantityMilli < required {
					return domain.Sale{}, repository.ErrInsufficientStock
				}
			}
			continue
		}
		if !product.TrackStock || settings.AllowNegativeStock {
			continue
		}
		balance := s.balances[balanceKey(websiteID, "product", productID)]
		if balance.QuantityMilli < quantity {
			return domain.Sale{}, repository.ErrInsufficientStock
		}
	}
	taxable := subtotal - discountMinor
	tax := int64(0)
	if settings.TaxEnabled {
		tax = domain.BasisPointsAmount(taxable, settings.TaxRateBps)
	}
	serviceCharge := int64(0)
	if settings.ServiceChargeEnabled {
		serviceCharge = domain.BasisPointsAmount(taxable, settings.ServiceChargeBps)
	}
	total, rounding := domain.RoundToNearest(taxable+tax+serviceCharge, int64(settings.RoundingMinor))
	paid := int64(0)
	salePayments := []domain.SalePayment{}
	for _, payment := range payments {
		method, ok := s.payments[payment.PaymentMethodID]
		if !ok || method.WebsiteID != websiteID || !method.Active {
			return domain.Sale{}, repository.ErrNotFound
		}
		if payment.AmountMinor <= 0 {
			return domain.Sale{}, repository.ErrPaymentMismatch
		}
		if payment.Reference != "" {
			for _, sale := range s.sales {
				for _, existing := range sale.Payments {
					if sale.WebsiteID == websiteID && existing.Reference == payment.Reference {
						return domain.Sale{}, repository.ErrConflict
					}
				}
			}
		}
		tendered := payment.TenderedMinor
		change := int64(0)
		if method.Kind == "cash" {
			if tendered == 0 {
				tendered = payment.AmountMinor
			}
			if tendered < payment.AmountMinor {
				return domain.Sale{}, repository.ErrPaymentMismatch
			}
			change = tendered - payment.AmountMinor
		}
		paid += payment.AmountMinor
		salePayments = append(salePayments, domain.SalePayment{
			ID: s.nextID("spm"), PaymentMethodID: method.ID, Kind: method.Kind,
			AmountMinor: payment.AmountMinor, TenderedMinor: tendered,
			ChangeMinor: change, Reference: payment.Reference,
		})
	}
	if paid != total {
		return domain.Sale{}, repository.ErrPaymentMismatch
	}
	now := time.Now().UTC()
	period := now.Format("20060102")
	sequenceKey := websiteID + "|sale|" + period
	s.sequences[sequenceKey]++
	brand := s.brands[websiteID]
	sale := domain.Sale{
		ID: s.nextID("sal"), WebsiteID: websiteID, ShiftID: shiftID, CashierID: userID, CustomerName: customerName,
		Number: formatSaleNumber(settings.TransactionNumberFormat, now, s.sequences[sequenceKey]),
		Status: "completed", IdempotencyKey: idempotencyKey,
		SubtotalMinor: subtotal, DiscountMinor: discountMinor, TaxMinor: tax,
		ServiceChargeMinor: serviceCharge, RoundingMinor: rounding, TotalMinor: total,
		BrandName: brand.Name, ReceiptHeader: brand.ReceiptHeader,
		ReceiptFooter: brand.ReceiptFooter, Payments: salePayments, CreatedAt: now,
	}
	for _, entry := range lines {
		balance := s.balances[balanceKey(websiteID, "product", entry.product.ID)]
		unitCost := balance.AverageCostMinor
		if recipe, ok := s.activeRecipeLocked(websiteID, entry.product.ID); ok && recipe.DeductOnSale {
			// Made-to-order products consume ingredients at sale time and
			// snapshot the recipe HPP as COGS.
			decorated := s.decorateRecipe(recipe)
			unitCost = decorated.UnitCostMinor
			for _, ingredient := range recipe.Items {
				required := ingredient.QuantityMilli * entry.item.QuantityMilli / recipe.YieldMilli
				ingredientBalance := s.balances[balanceKey(websiteID, "raw_material", ingredient.RawMaterialID)]
				s.applyMovementLocked(websiteID, userID, "raw_material", ingredient.RawMaterialID, "sale",
					-required, ingredientBalance.AverageCostMinor, "sale", sale.ID, "")
			}
			cogs += domain.LineValueMinor(entry.item.QuantityMilli, unitCost)
		} else if entry.product.TrackStock {
			s.applyMovementLocked(websiteID, userID, "product", entry.product.ID, "sale",
				-entry.item.QuantityMilli, unitCost, "sale", sale.ID, "")
			cogs += domain.LineValueMinor(entry.item.QuantityMilli, unitCost)
		}
		sale.Items = append(sale.Items, domain.SaleItem{
			ID: s.nextID("sit"), ProductID: entry.product.ID, ProductName: entry.product.Name,
			SKU: entry.product.SKU, QuantityMilli: entry.item.QuantityMilli,
			UnitPriceMinor: entry.product.PriceMinor, UnitCostMinor: unitCost,
			LineTotalMinor: domain.LineValueMinor(entry.item.QuantityMilli, entry.product.PriceMinor),
		})
	}
	sale.COGSMinor = cogs
	s.sales[sale.ID] = sale
	for _, payment := range salePayments {
		if payment.Kind == "credit" && payment.AmountMinor > 0 {
			due := dueDate
			if due == "" {
				due = now.AddDate(0, 0, 14).Format("2006-01-02")
			}
			s.receivables = append(s.receivables, domain.Receivable{
				ID: s.nextID("rcv"), WebsiteID: websiteID, SaleID: sale.ID,
				CustomerName: customerName, AmountMinor: payment.AmountMinor,
				DueDate: due, CreatedAt: now,
			})
		}
	}
	s.addSaleJournalLocked(websiteID, userID, sale, false)
	return s.decorateSale(sale), nil
}

func (s *Store) addSaleJournalLocked(websiteID, userID string, sale domain.Sale, reversal bool) {
	lines := []domain.JournalLine{}
	for _, payment := range sale.Payments {
		accountCode, accountName := "1110", "Non-cash clearing"
		if payment.Kind == "cash" {
			accountCode, accountName = "1100", "Cash"
		}
		if payment.Kind == "credit" {
			accountCode, accountName = "1200", "Accounts receivable"
		}
		line := domain.JournalLine{AccountCode: accountCode, AccountName: accountName, DebitMinor: payment.AmountMinor}
		if reversal {
			line.DebitMinor, line.CreditMinor = 0, payment.AmountMinor
		}
		lines = append(lines, line)
	}
	revenue := sale.TotalMinor - sale.TaxMinor - sale.ServiceChargeMinor - sale.RoundingMinor
	if revenue != 0 {
		line := domain.JournalLine{AccountCode: "4100", AccountName: "Sales revenue", CreditMinor: revenue}
		if reversal {
			line.CreditMinor, line.DebitMinor = 0, revenue
		}
		lines = append(lines, line)
	}
	if sale.TaxMinor+sale.ServiceChargeMinor+sale.RoundingMinor != 0 {
		amount := sale.TaxMinor + sale.ServiceChargeMinor + sale.RoundingMinor
		line := domain.JournalLine{AccountCode: "2200", AccountName: "Tax and service payable", CreditMinor: amount}
		if reversal {
			line.CreditMinor, line.DebitMinor = 0, amount
		}
		lines = append(lines, line)
	}
	if sale.COGSMinor > 0 {
		cogsLine := domain.JournalLine{AccountCode: "5100", AccountName: "Cost of goods sold", DebitMinor: sale.COGSMinor}
		inventoryLine := domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", CreditMinor: sale.COGSMinor}
		if reversal {
			cogsLine.DebitMinor, cogsLine.CreditMinor = 0, sale.COGSMinor
			inventoryLine.CreditMinor, inventoryLine.DebitMinor = 0, sale.COGSMinor
		}
		lines = append(lines, cogsLine, inventoryLine)
	}
	sourceType := "sale"
	if reversal {
		sourceType = "sale_void"
	}
	s.addJournalLocked(websiteID, userID, sourceType, sale.ID, "Sale "+sale.Number, lines)
}

func (s *Store) decorateSale(sale domain.Sale) domain.Sale {
	if user, ok := s.users[sale.CashierID]; ok {
		sale.CashierName = user.Name
	}
	return sale
}

func (s *Store) Sales(_ context.Context, websiteID string, limit, offset int) ([]domain.Sale, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensurePOSMaps()
	out := []domain.Sale{}
	for _, sale := range s.sales {
		if sale.WebsiteID == websiteID {
			out = append(out, s.decorateSale(sale))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) SaleByID(_ context.Context, websiteID, saleID string) (domain.Sale, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensurePOSMaps()
	sale, ok := s.sales[saleID]
	if !ok || sale.WebsiteID != websiteID {
		return domain.Sale{}, repository.ErrNotFound
	}
	return s.decorateSale(sale), nil
}

func (s *Store) VoidSale(_ context.Context, websiteID, saleID, userID, reason string) (domain.Sale, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePOSMaps()
	s.ensureInventoryMaps()
	sale, ok := s.sales[saleID]
	if !ok || sale.WebsiteID != websiteID {
		return domain.Sale{}, repository.ErrNotFound
	}
	if sale.Status == "voided" {
		return domain.Sale{}, repository.ErrConflict
	}
	for _, item := range sale.Items {
		product := s.products[item.ProductID]
		remaining := item.QuantityMilli - item.ReturnedQuantityMilli
		if product.TrackStock && remaining > 0 {
			s.applyMovementLocked(websiteID, userID, "product", item.ProductID, "sale_void",
				remaining, item.UnitCostMinor, "sale", sale.ID, reason)
		}
	}
	sale.Status = "voided"
	sale.VoidReason = reason
	s.sales[sale.ID] = sale
	s.addSaleJournalLocked(websiteID, userID, sale, true)
	return s.decorateSale(sale), nil
}

func (s *Store) ReturnSale(_ context.Context, websiteID, saleID, userID, refundKind, reason string, items []domain.ReturnItem) (domain.SaleReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePOSMaps()
	s.ensureInventoryMaps()
	sale, ok := s.sales[saleID]
	if !ok || sale.WebsiteID != websiteID {
		return domain.SaleReturn{}, repository.ErrNotFound
	}
	if sale.Status == "voided" || sale.Status == "returned" {
		return domain.SaleReturn{}, repository.ErrConflict
	}
	byID := map[string]int{}
	for i, item := range sale.Items {
		byID[item.ID] = i
	}
	for _, entry := range items {
		index, ok := byID[entry.SaleItemID]
		if !ok {
			return domain.SaleReturn{}, repository.ErrNotFound
		}
		item := sale.Items[index]
		if entry.QuantityMilli <= 0 || item.ReturnedQuantityMilli+entry.QuantityMilli > item.QuantityMilli {
			return domain.SaleReturn{}, repository.ErrConflict
		}
	}
	shiftID := ""
	for _, shift := range s.shifts {
		if shift.WebsiteID == websiteID && shift.UserID == userID && shift.Status == "open" {
			shiftID = shift.ID
		}
	}
	refund := int64(0)
	refundCOGS := int64(0)
	for _, entry := range items {
		index := byID[entry.SaleItemID]
		item := sale.Items[index]
		// Refund follows the discounted share of the line value.
		lineRefund := domain.LineValueMinor(entry.QuantityMilli, item.UnitPriceMinor)
		if sale.SubtotalMinor > 0 {
			lineRefund = lineRefund * (sale.SubtotalMinor - sale.DiscountMinor) / sale.SubtotalMinor
		}
		refund += lineRefund
		refundCOGS += domain.LineValueMinor(entry.QuantityMilli, item.UnitCostMinor)
		product := s.products[item.ProductID]
		if product.TrackStock {
			s.applyMovementLocked(websiteID, userID, "product", item.ProductID, "sale_return",
				entry.QuantityMilli, item.UnitCostMinor, "sale", sale.ID, reason)
		}
		sale.Items[index].ReturnedQuantityMilli += entry.QuantityMilli
	}
	fullyReturned := true
	for _, item := range sale.Items {
		if item.ReturnedQuantityMilli < item.QuantityMilli {
			fullyReturned = false
		}
	}
	if fullyReturned {
		sale.Status = "returned"
	} else {
		sale.Status = "partially_returned"
	}
	s.sales[sale.ID] = sale
	saleReturn := domain.SaleReturn{
		ID: s.nextID("ret"), SaleID: sale.ID, RefundKind: refundKind,
		RefundMinor: refund, Reason: reason,
	}
	s.saleReturns = append(s.saleReturns, saleReturnRecord{
		shiftID: shiftID, refundKind: refundKind, refundMinor: refund,
	})
	accountCode, accountName := "1110", "Non-cash clearing"
	if refundKind == "cash" {
		accountCode, accountName = "1100", "Cash"
	}
	if refundKind == "credit" {
		accountCode, accountName = "1200", "Accounts receivable"
	}
	lines := []domain.JournalLine{
		{AccountCode: "4100", AccountName: "Sales revenue", DebitMinor: refund},
		{AccountCode: accountCode, AccountName: accountName, CreditMinor: refund},
	}
	if refundCOGS > 0 {
		lines = append(lines,
			domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", DebitMinor: refundCOGS},
			domain.JournalLine{AccountCode: "5100", AccountName: "Cost of goods sold", CreditMinor: refundCOGS})
	}
	s.addJournalLocked(websiteID, userID, "sale_return", saleReturn.ID, "Return for sale "+sale.Number, lines)
	saleReturn.Sale = s.decorateSale(sale)
	return saleReturn, nil
}

func (s *Store) SalesSummary(_ context.Context, websiteID string) (domain.SalesSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.ensurePOSMaps()
	summary := domain.SalesSummary{ByKind: map[string]int64{}}
	for _, sale := range s.sales {
		if sale.WebsiteID != websiteID || sale.Status == "voided" {
			continue
		}
		summary.SalesCount++
		summary.TotalMinor += sale.TotalMinor
		summary.DiscountMinor += sale.DiscountMinor
		summary.TaxMinor += sale.TaxMinor
		summary.COGSMinor += sale.COGSMinor
		for _, payment := range sale.Payments {
			summary.ByKind[payment.Kind] += payment.AmountMinor
		}
	}
	summary.GrossProfitMinor = summary.TotalMinor - summary.TaxMinor - summary.COGSMinor
	for _, shift := range s.shifts {
		if shift.WebsiteID == websiteID && shift.Status == "open" {
			summary.OpenShifts++
		}
	}
	return summary, nil
}
