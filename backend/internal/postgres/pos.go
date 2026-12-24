package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) Catalog(ctx context.Context, websiteID string) ([]domain.CatalogItem, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	products, err := r.queries.ListProducts(ctx, db.ListProductsParams{WebsiteID: websiteUUID, Limit: 1000, Offset: 0})
	if err != nil {
		return nil, err
	}
	out := []domain.CatalogItem{}
	for _, product := range products {
		if !product.Active {
			continue
		}
		available := int64(0)
		balance, err := r.queries.GetStockBalance(ctx, db.GetStockBalanceParams{
			WebsiteID: websiteUUID, ItemType: "product", ItemID: product.ID,
		})
		if err == nil {
			available = balance.QuantityMilli
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		out = append(out, domain.CatalogItem{
			ProductID: uuidString(product.ID), SKU: product.Sku, Name: product.Name,
			CategoryID: uuidString(product.CategoryID), PriceMinor: product.PriceMinor,
			TrackStock: product.TrackStock, AvailableMilli: available,
		})
	}
	return out, nil
}

func (r *Repository) decorateShift(ctx context.Context, queries *db.Queries, row db.Shift) (domain.Shift, error) {
	shift := domain.Shift{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		UserID: uuidString(row.UserID), Status: row.Status,
		OpeningCashMinor: row.OpeningCashMinor, Note: row.Note, OpenedAt: row.OpenedAt.Time,
	}
	if user, err := queries.GetUserByID(ctx, row.UserID); err == nil {
		shift.UserName = user.Name
	}
	salesTotals, err := queries.ShiftSalesTotals(ctx, row.ID)
	if err != nil {
		return domain.Shift{}, err
	}
	shift.CashSalesMinor = salesTotals.CashSalesMinor
	shift.NonCashSalesMinor = salesTotals.NonCashSalesMinor
	cashTotals, err := queries.ShiftCashTotals(ctx, row.ID)
	if err != nil {
		return domain.Shift{}, err
	}
	shift.CashInMinor = cashTotals.CashInMinor
	shift.CashOutMinor = cashTotals.CashOutMinor
	refunds, err := queries.ShiftRefundTotal(ctx, row.ID)
	if err != nil {
		return domain.Shift{}, err
	}
	shift.CashRefundsMinor = refunds
	shift.ExpectedCashMinor = shift.OpeningCashMinor + shift.CashSalesMinor -
		shift.CashRefundsMinor + shift.CashInMinor - shift.CashOutMinor
	if row.CountedCashMinor.Valid {
		shift.CountedCashMinor = &row.CountedCashMinor.Int64
	}
	if row.VarianceMinor.Valid {
		shift.VarianceMinor = &row.VarianceMinor.Int64
	}
	if row.ClosedAt.Valid {
		closed := row.ClosedAt.Time
		shift.ClosedAt = &closed
	}
	return shift, nil
}

func (r *Repository) OpenShift(ctx context.Context, websiteID, userID string, openingCashMinor int64) (domain.Shift, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Shift{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Shift{}, err
	}
	row, err := r.queries.CreateShift(ctx, db.CreateShiftParams{
		WebsiteID: websiteUUID, UserID: userUUID, OpeningCashMinor: openingCashMinor,
	})
	if err != nil {
		if mapped := mapErr(err); errors.Is(mapped, repository.ErrConflict) {
			return domain.Shift{}, repository.ErrShiftAlreadyOpen
		}
		return domain.Shift{}, err
	}
	return r.decorateShift(ctx, r.queries, row)
}

func (r *Repository) CurrentShift(ctx context.Context, websiteID, userID string) (domain.Shift, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Shift{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Shift{}, err
	}
	row, err := r.queries.GetOpenShift(ctx, db.GetOpenShiftParams{WebsiteID: websiteUUID, UserID: userUUID})
	if err != nil {
		return domain.Shift{}, mapErr(err)
	}
	return r.decorateShift(ctx, r.queries, row)
}

func (r *Repository) Shifts(ctx context.Context, websiteID string, limit, offset int) ([]domain.Shift, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListShifts(ctx, db.ListShiftsParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Shift, 0, len(rows))
	for _, row := range rows {
		decorated, err := r.decorateShift(ctx, r.queries, row)
		if err != nil {
			return nil, err
		}
		out = append(out, decorated)
	}
	return out, nil
}

func (r *Repository) ShiftCashMovement(ctx context.Context, websiteID, shiftID, userID, movementType string, amountMinor int64, reason string) (domain.Shift, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Shift{}, err
	}
	shiftUUID, err := parseUUID(shiftID)
	if err != nil {
		return domain.Shift{}, err
	}
	userUUID, _ := optionalUUID(userID)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Shift{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetShiftForUpdate(ctx, db.GetShiftForUpdateParams{ID: shiftUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Shift{}, mapErr(err)
	}
	if row.Status != "open" {
		return domain.Shift{}, repository.ErrConflict
	}
	if _, err := queries.CreateShiftCashMovement(ctx, db.CreateShiftCashMovementParams{
		ShiftID: shiftUUID, MovementType: movementType, AmountMinor: amountMinor,
		Reason: reason, CreatedBy: userUUID,
	}); err != nil {
		return domain.Shift{}, err
	}
	decorated, err := r.decorateShift(ctx, queries, row)
	if err != nil {
		return domain.Shift{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Shift{}, err
	}
	return decorated, nil
}

func (r *Repository) CloseShift(ctx context.Context, websiteID, shiftID, userID string, countedCashMinor int64, note string) (domain.Shift, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Shift{}, err
	}
	shiftUUID, err := parseUUID(shiftID)
	if err != nil {
		return domain.Shift{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Shift{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetShiftForUpdate(ctx, db.GetShiftForUpdateParams{ID: shiftUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Shift{}, mapErr(err)
	}
	if row.Status != "open" {
		return domain.Shift{}, repository.ErrConflict
	}
	decorated, err := r.decorateShift(ctx, queries, row)
	if err != nil {
		return domain.Shift{}, err
	}
	variance := countedCashMinor - decorated.ExpectedCashMinor
	if variance != 0 && strings.TrimSpace(note) == "" {
		return domain.Shift{}, repository.ErrVarianceNoteRequired
	}
	closed, err := queries.CloseShift(ctx, db.CloseShiftParams{
		ID:                shiftUUID,
		CountedCashMinor:  pgtype.Int8{Int64: countedCashMinor, Valid: true},
		ExpectedCashMinor: pgtype.Int8{Int64: decorated.ExpectedCashMinor, Valid: true},
		VarianceMinor:     pgtype.Int8{Int64: variance, Valid: true},
		Note:              note,
	})
	if err != nil {
		return domain.Shift{}, err
	}
	result, err := r.decorateShift(ctx, queries, closed)
	if err != nil {
		return domain.Shift{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Shift{}, err
	}
	return result, nil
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

func sale(row db.Sale) domain.Sale {
	return domain.Sale{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		ShiftID: uuidString(row.ShiftID), CashierID: uuidString(row.CashierID), CustomerName: row.CustomerName,
		Number: row.Number, Status: row.Status, IdempotencyKey: row.IdempotencyKey,
		SubtotalMinor: row.SubtotalMinor, DiscountMinor: row.DiscountMinor,
		TaxMinor: row.TaxMinor, ServiceChargeMinor: row.ServiceChargeMinor,
		RoundingMinor: row.RoundingMinor, TotalMinor: row.TotalMinor,
		COGSMinor: row.CogsMinor, BrandName: row.BrandName,
		ReceiptHeader: row.ReceiptHeader, ReceiptFooter: row.ReceiptFooter,
		VoidReason: row.VoidReason, CreatedAt: row.CreatedAt.Time,
	}
}

func (r *Repository) decorateSale(ctx context.Context, queries *db.Queries, row db.Sale) (domain.Sale, error) {
	value := sale(row)
	if user, err := queries.GetUserByID(ctx, row.CashierID); err == nil {
		value.CashierName = user.Name
	}
	items, err := queries.ListSaleItems(ctx, row.ID)
	if err != nil {
		return domain.Sale{}, err
	}
	value.Items = make([]domain.SaleItem, 0, len(items))
	for _, item := range items {
		value.Items = append(value.Items, domain.SaleItem{
			ID: uuidString(item.ID), ProductID: uuidString(item.ProductID),
			ProductName: item.ProductName, SKU: item.Sku,
			QuantityMilli: item.QuantityMilli, ReturnedQuantityMilli: item.ReturnedQuantityMilli,
			UnitPriceMinor: item.UnitPriceMinor, UnitCostMinor: item.UnitCostMinor,
			LineTotalMinor: item.LineTotalMinor,
		})
	}
	payments, err := queries.ListSalePayments(ctx, row.ID)
	if err != nil {
		return domain.Sale{}, err
	}
	value.Payments = make([]domain.SalePayment, 0, len(payments))
	for _, payment := range payments {
		value.Payments = append(value.Payments, domain.SalePayment{
			ID: uuidString(payment.ID), PaymentMethodID: uuidString(payment.PaymentMethodID),
			Kind: payment.Kind, AmountMinor: payment.AmountMinor,
			TenderedMinor: payment.TenderedMinor, ChangeMinor: payment.ChangeMinor,
			Reference: payment.Reference,
		})
	}
	return value, nil
}

func addSaleJournalTx(ctx context.Context, queries *db.Queries, websiteID, userID pgtype.UUID, value domain.Sale, reversal bool) error {
	lines := []domain.JournalLine{}
	for _, payment := range value.Payments {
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
	revenue := value.TotalMinor - value.TaxMinor - value.ServiceChargeMinor - value.RoundingMinor
	if revenue != 0 {
		line := domain.JournalLine{AccountCode: "4100", AccountName: "Sales revenue", CreditMinor: revenue}
		if reversal {
			line.CreditMinor, line.DebitMinor = 0, revenue
		}
		lines = append(lines, line)
	}
	if amount := value.TaxMinor + value.ServiceChargeMinor + value.RoundingMinor; amount != 0 {
		line := domain.JournalLine{AccountCode: "2200", AccountName: "Tax and service payable", CreditMinor: amount}
		if reversal {
			line.CreditMinor, line.DebitMinor = 0, amount
		}
		lines = append(lines, line)
	}
	if value.COGSMinor > 0 {
		cogsLine := domain.JournalLine{AccountCode: "5100", AccountName: "Cost of goods sold", DebitMinor: value.COGSMinor}
		inventoryLine := domain.JournalLine{AccountCode: "1300", AccountName: "Inventory", CreditMinor: value.COGSMinor}
		if reversal {
			cogsLine.DebitMinor, cogsLine.CreditMinor = 0, value.COGSMinor
			inventoryLine.CreditMinor, inventoryLine.DebitMinor = 0, value.COGSMinor
		}
		lines = append(lines, cogsLine, inventoryLine)
	}
	sourceType := "sale"
	if reversal {
		sourceType = "sale_void"
	}
	saleUUID, _ := parseUUID(value.ID)
	_ = saleUUID
	return addJournalTx(ctx, queries, websiteID, userID, sourceType, value.ID, "Sale "+value.Number, lines)
}

func (r *Repository) Checkout(ctx context.Context, websiteID, userID, idempotencyKey, customerName, dueDate string, items []domain.CheckoutItem, payments []domain.CheckoutPayment, discountMinor int64) (domain.Sale, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Sale{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Sale{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Sale{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)

	if existing, err := queries.GetSaleByIdempotencyKey(ctx, db.GetSaleByIdempotencyKeyParams{
		WebsiteID: websiteUUID, IdempotencyKey: idempotencyKey,
	}); err == nil {
		decorated, err := r.decorateSale(ctx, queries, existing)
		if err != nil {
			return domain.Sale{}, err
		}
		decorated.Replayed = true
		return decorated, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Sale{}, err
	}

	settingsRow, err := queries.GetWebsiteSettings(ctx, websiteUUID)
	if err != nil {
		return domain.Sale{}, mapErr(err)
	}
	var shiftUUID pgtype.UUID
	if shift, err := queries.GetOpenShift(ctx, db.GetOpenShiftParams{WebsiteID: websiteUUID, UserID: userUUID}); err == nil {
		shiftUUID = shift.ID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Sale{}, err
	}
	if settingsRow.RequireShift && !shiftUUID.Valid {
		return domain.Sale{}, repository.ErrShiftRequired
	}

	type line struct {
		product db.Product
		item    domain.CheckoutItem
	}
	lines := []line{}
	subtotal := int64(0)
	needed := map[string]int64{}
	for _, item := range items {
		productUUID, err := parseUUID(item.ProductID)
		if err != nil {
			return domain.Sale{}, err
		}
		product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: productUUID, WebsiteID: websiteUUID})
		if err != nil {
			return domain.Sale{}, mapErr(err)
		}
		if !product.Active {
			return domain.Sale{}, repository.ErrInactiveProduct
		}
		needed[item.ProductID] += item.QuantityMilli
		subtotal += domain.LineValueMinor(item.QuantityMilli, product.PriceMinor)
		lines = append(lines, line{product: product, item: item})
	}
	if discountMinor < 0 || discountMinor > subtotal {
		return domain.Sale{}, repository.ErrPaymentMismatch
	}
	for productID, quantity := range needed {
		productUUID, _ := parseUUID(productID)
		product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: productUUID, WebsiteID: websiteUUID})
		if err != nil {
			return domain.Sale{}, mapErr(err)
		}
		if recipe, err := queries.GetActiveRecipeForProduct(ctx, db.GetActiveRecipeForProductParams{WebsiteID: websiteUUID, ProductID: productUUID}); err == nil && recipe.DeductOnSale {
			if settingsRow.AllowNegativeStock {
				continue
			}
			ingredients, err := queries.ListRecipeItems(ctx, recipe.ID)
			if err != nil {
				return domain.Sale{}, err
			}
			for _, ingredient := range ingredients {
				required := ingredient.QuantityMilli * quantity / recipe.YieldMilli
				balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
					WebsiteID: websiteUUID, ItemType: "raw_material", ItemID: ingredient.RawMaterialID,
				})
				available := int64(0)
				if err == nil {
					available = balance.QuantityMilli
				} else if !errors.Is(err, pgx.ErrNoRows) {
					return domain.Sale{}, err
				}
				if available < required {
					return domain.Sale{}, repository.ErrInsufficientStock
				}
			}
			continue
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return domain.Sale{}, err
		}
		if !product.TrackStock || settingsRow.AllowNegativeStock {
			continue
		}
		balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
			WebsiteID: websiteUUID, ItemType: "product", ItemID: productUUID,
		})
		available := int64(0)
		if err == nil {
			available = balance.QuantityMilli
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return domain.Sale{}, err
		}
		if available < quantity {
			return domain.Sale{}, repository.ErrInsufficientStock
		}
	}
	taxable := subtotal - discountMinor
	tax := int64(0)
	if settingsRow.TaxEnabled {
		tax = domain.BasisPointsAmount(taxable, int(settingsRow.TaxRateBps))
	}
	serviceCharge := int64(0)
	if settingsRow.ServiceChargeEnabled {
		serviceCharge = domain.BasisPointsAmount(taxable, int(settingsRow.ServiceChargeBps))
	}
	total, rounding := domain.RoundToNearest(taxable+tax+serviceCharge, settingsRow.RoundingMinor)

	type resolvedPayment struct {
		method  db.PaymentMethod
		payment domain.CheckoutPayment
		change  int64
	}
	resolved := []resolvedPayment{}
	paid := int64(0)
	for _, payment := range payments {
		methodUUID, err := parseUUID(payment.PaymentMethodID)
		if err != nil {
			return domain.Sale{}, err
		}
		method, err := queries.GetPaymentMethodByID(ctx, db.GetPaymentMethodByIDParams{ID: methodUUID, WebsiteID: websiteUUID})
		if err != nil {
			return domain.Sale{}, mapErr(err)
		}
		if !method.Active || payment.AmountMinor <= 0 {
			return domain.Sale{}, repository.ErrPaymentMismatch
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
			payment.TenderedMinor = tendered
		}
		paid += payment.AmountMinor
		resolved = append(resolved, resolvedPayment{method: method, payment: payment, change: change})
	}
	if paid != total {
		return domain.Sale{}, repository.ErrPaymentMismatch
	}

	brand, err := queries.GetBrandConfig(ctx, websiteUUID)
	if err != nil {
		return domain.Sale{}, mapErr(err)
	}
	now := time.Now().UTC()
	sequence, err := queries.NextDocumentSequence(ctx, db.NextDocumentSequenceParams{
		WebsiteID: websiteUUID, DocumentType: "sale", Period: now.Format("20060102"),
	})
	if err != nil {
		return domain.Sale{}, err
	}
	number := formatSaleNumber(settingsRow.TransactionNumberFormat, now, sequence)

	// COGS from current average costs, read under the balance row locks
	// taken above for tracked products.
	cogs := int64(0)
	unitCosts := make([]int64, len(lines))
	recipeByLine := make([]*db.Recipe, len(lines))
	for i, entry := range lines {
		if recipe, err := queries.GetActiveRecipeForProduct(ctx, db.GetActiveRecipeForProductParams{WebsiteID: websiteUUID, ProductID: entry.product.ID}); err == nil && recipe.DeductOnSale {
			recipeCopy := recipe
			recipeByLine[i] = &recipeCopy
			decorated, err := r.decorateRecipe(ctx, queries, recipe)
			if err != nil {
				return domain.Sale{}, err
			}
			unitCosts[i] = decorated.UnitCostMinor
			cogs += domain.LineValueMinor(entry.item.QuantityMilli, unitCosts[i])
			continue
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return domain.Sale{}, err
		}
		if !entry.product.TrackStock {
			continue
		}
		balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
			WebsiteID: websiteUUID, ItemType: "product", ItemID: entry.product.ID,
		})
		if err == nil {
			unitCosts[i] = balance.AverageCostMinor
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return domain.Sale{}, err
		}
		cogs += domain.LineValueMinor(entry.item.QuantityMilli, unitCosts[i])
	}

	row, err := queries.CreateSale(ctx, db.CreateSaleParams{
		WebsiteID: websiteUUID, ShiftID: shiftUUID, CashierID: userUUID, CustomerName: customerName,
		Number: number, Status: "completed", IdempotencyKey: idempotencyKey,
		SubtotalMinor: subtotal, DiscountMinor: discountMinor, TaxMinor: tax,
		ServiceChargeMinor: serviceCharge, RoundingMinor: rounding, TotalMinor: total,
		CogsMinor: cogs, BrandName: brand.Name, ReceiptHeader: brand.ReceiptHeader,
		ReceiptFooter: brand.ReceiptFooter,
	})
	if err != nil {
		return domain.Sale{}, mapErr(err)
	}
	for i, entry := range lines {
		if _, err := queries.CreateSaleItem(ctx, db.CreateSaleItemParams{
			SaleID: row.ID, ProductID: entry.product.ID, ProductName: entry.product.Name,
			Sku: entry.product.Sku, QuantityMilli: entry.item.QuantityMilli,
			UnitPriceMinor: entry.product.PriceMinor, UnitCostMinor: unitCosts[i],
			LineTotalMinor: domain.LineValueMinor(entry.item.QuantityMilli, entry.product.PriceMinor),
		}); err != nil {
			return domain.Sale{}, err
		}
		if recipeByLine[i] != nil {
			ingredients, err := queries.ListRecipeItems(ctx, recipeByLine[i].ID)
			if err != nil {
				return domain.Sale{}, err
			}
			for _, ingredient := range ingredients {
				required := ingredient.QuantityMilli * entry.item.QuantityMilli / recipeByLine[i].YieldMilli
				balance, err := queries.GetStockBalanceForUpdate(ctx, db.GetStockBalanceForUpdateParams{
					WebsiteID: websiteUUID, ItemType: "raw_material", ItemID: ingredient.RawMaterialID,
				})
				ingredientCost := int64(0)
				if err == nil {
					ingredientCost = balance.AverageCostMinor
				} else if !errors.Is(err, pgx.ErrNoRows) {
					return domain.Sale{}, err
				}
				if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, "raw_material", ingredient.RawMaterialID,
					"sale", -required, ingredientCost, "sale", uuidString(row.ID), "", pgtype.UUID{}); err != nil {
					return domain.Sale{}, err
				}
			}
		} else if entry.product.TrackStock {
			if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, "product", entry.product.ID,
				"sale", -entry.item.QuantityMilli, unitCosts[i], "sale", uuidString(row.ID), "", pgtype.UUID{}); err != nil {
				return domain.Sale{}, err
			}
		}
	}
	for _, entry := range resolved {
		if _, err := queries.CreateSalePayment(ctx, db.CreateSalePaymentParams{
			SaleID: row.ID, WebsiteID: websiteUUID, PaymentMethodID: entry.method.ID,
			Kind: entry.method.Kind, AmountMinor: entry.payment.AmountMinor,
			TenderedMinor: entry.payment.TenderedMinor, ChangeMinor: entry.change,
			Reference: entry.payment.Reference,
		}); err != nil {
			return domain.Sale{}, mapErr(err)
		}
	}
	for _, entry := range resolved {
		if entry.method.Kind == "credit" && entry.payment.AmountMinor > 0 {
			due := time.Now().UTC().AddDate(0, 0, 14)
			if dueDate != "" {
				if parsed, err := time.Parse("2006-01-02", dueDate); err == nil {
					due = parsed
				}
			}
			if _, err := queries.CreateReceivable(ctx, db.CreateReceivableParams{
				WebsiteID: websiteUUID, SaleID: row.ID, CustomerName: customerName,
				AmountMinor: entry.payment.AmountMinor,
				DueDate:     pgtype.Date{Time: due, Valid: true},
			}); err != nil {
				return domain.Sale{}, err
			}
		}
	}
	decorated, err := r.decorateSale(ctx, queries, row)
	if err != nil {
		return domain.Sale{}, err
	}
	if err := addSaleJournalTx(ctx, queries, websiteUUID, userUUID, decorated, false); err != nil {
		return domain.Sale{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Sale{}, mapErr(err)
	}
	return decorated, nil
}

func (r *Repository) Sales(ctx context.Context, websiteID string, limit, offset int) ([]domain.Sale, int, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListSales(ctx, db.ListSalesParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountSales(ctx, websiteUUID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Sale, 0, len(rows))
	for _, row := range rows {
		decorated, err := r.decorateSale(ctx, r.queries, row)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, decorated)
	}
	return out, int(total), nil
}

func (r *Repository) SaleByID(ctx context.Context, websiteID, saleID string) (domain.Sale, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Sale{}, err
	}
	saleUUID, err := parseUUID(saleID)
	if err != nil {
		return domain.Sale{}, err
	}
	row, err := r.queries.GetSale(ctx, db.GetSaleParams{ID: saleUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Sale{}, mapErr(err)
	}
	return r.decorateSale(ctx, r.queries, row)
}

func (r *Repository) VoidSale(ctx context.Context, websiteID, saleID, userID, reason string) (domain.Sale, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Sale{}, err
	}
	saleUUID, err := parseUUID(saleID)
	if err != nil {
		return domain.Sale{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Sale{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Sale{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetSaleForUpdate(ctx, db.GetSaleForUpdateParams{ID: saleUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Sale{}, mapErr(err)
	}
	if row.Status == "voided" {
		return domain.Sale{}, repository.ErrConflict
	}
	items, err := queries.ListSaleItemsForUpdate(ctx, saleUUID)
	if err != nil {
		return domain.Sale{}, err
	}
	for _, item := range items {
		product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: item.ProductID, WebsiteID: websiteUUID})
		if err != nil {
			return domain.Sale{}, mapErr(err)
		}
		remaining := item.QuantityMilli - item.ReturnedQuantityMilli
		if product.TrackStock && remaining > 0 {
			if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, "product", item.ProductID,
				"sale_void", remaining, item.UnitCostMinor, "sale", saleID, reason, pgtype.UUID{}); err != nil {
				return domain.Sale{}, err
			}
		}
	}
	if err := queries.UpdateSaleStatus(ctx, db.UpdateSaleStatusParams{
		ID: saleUUID, Status: "voided", VoidReason: reason,
	}); err != nil {
		return domain.Sale{}, err
	}
	row.Status = "voided"
	row.VoidReason = reason
	decorated, err := r.decorateSale(ctx, queries, row)
	if err != nil {
		return domain.Sale{}, err
	}
	if err := addSaleJournalTx(ctx, queries, websiteUUID, userUUID, decorated, true); err != nil {
		return domain.Sale{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Sale{}, err
	}
	return decorated, nil
}

func (r *Repository) ReturnSale(ctx context.Context, websiteID, saleID, userID, refundKind, reason string, items []domain.ReturnItem) (domain.SaleReturn, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.SaleReturn{}, err
	}
	saleUUID, err := parseUUID(saleID)
	if err != nil {
		return domain.SaleReturn{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.SaleReturn{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.SaleReturn{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetSaleForUpdate(ctx, db.GetSaleForUpdateParams{ID: saleUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.SaleReturn{}, mapErr(err)
	}
	if row.Status == "voided" || row.Status == "returned" {
		return domain.SaleReturn{}, repository.ErrConflict
	}
	saleItems, err := queries.ListSaleItemsForUpdate(ctx, saleUUID)
	if err != nil {
		return domain.SaleReturn{}, err
	}
	byID := map[string]int{}
	for i, item := range saleItems {
		byID[uuidString(item.ID)] = i
	}
	for _, entry := range items {
		index, ok := byID[entry.SaleItemID]
		if !ok {
			return domain.SaleReturn{}, repository.ErrNotFound
		}
		item := saleItems[index]
		if entry.QuantityMilli <= 0 || item.ReturnedQuantityMilli+entry.QuantityMilli > item.QuantityMilli {
			return domain.SaleReturn{}, repository.ErrConflict
		}
	}
	var shiftUUID pgtype.UUID
	if shift, err := queries.GetOpenShift(ctx, db.GetOpenShiftParams{WebsiteID: websiteUUID, UserID: userUUID}); err == nil {
		shiftUUID = shift.ID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.SaleReturn{}, err
	}
	refund := int64(0)
	refundCOGS := int64(0)
	type pendingReturn struct {
		item       db.SaleItem
		quantity   int64
		lineRefund int64
	}
	pending := []pendingReturn{}
	for _, entry := range items {
		index := byID[entry.SaleItemID]
		item := saleItems[index]
		lineRefund := domain.LineValueMinor(entry.QuantityMilli, item.UnitPriceMinor)
		if row.SubtotalMinor > 0 {
			lineRefund = lineRefund * (row.SubtotalMinor - row.DiscountMinor) / row.SubtotalMinor
		}
		refund += lineRefund
		refundCOGS += domain.LineValueMinor(entry.QuantityMilli, item.UnitCostMinor)
		product, err := queries.GetProductByID(ctx, db.GetProductByIDParams{ID: item.ProductID, WebsiteID: websiteUUID})
		if err != nil {
			return domain.SaleReturn{}, mapErr(err)
		}
		if product.TrackStock {
			if _, err := applyMovementTx(ctx, queries, websiteUUID, userUUID, "product", item.ProductID,
				"sale_return", entry.QuantityMilli, item.UnitCostMinor, "sale", saleID, reason, pgtype.UUID{}); err != nil {
				return domain.SaleReturn{}, err
			}
		}
		saleItems[index].ReturnedQuantityMilli += entry.QuantityMilli
		if err := queries.UpdateSaleItemReturned(ctx, db.UpdateSaleItemReturnedParams{
			ID: item.ID, ReturnedQuantityMilli: saleItems[index].ReturnedQuantityMilli,
		}); err != nil {
			return domain.SaleReturn{}, err
		}
		pending = append(pending, pendingReturn{item: item, quantity: entry.QuantityMilli, lineRefund: lineRefund})
	}
	fullyReturned := true
	for _, item := range saleItems {
		if item.ReturnedQuantityMilli < item.QuantityMilli {
			fullyReturned = false
		}
	}
	status := "partially_returned"
	if fullyReturned {
		status = "returned"
	}
	if err := queries.UpdateSaleStatus(ctx, db.UpdateSaleStatusParams{
		ID: saleUUID, Status: status, VoidReason: row.VoidReason,
	}); err != nil {
		return domain.SaleReturn{}, err
	}
	saleReturn, err := queries.CreateSaleReturn(ctx, db.CreateSaleReturnParams{
		WebsiteID: websiteUUID, SaleID: saleUUID, ShiftID: shiftUUID,
		RefundKind: refundKind, RefundMinor: refund, Reason: reason, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.SaleReturn{}, err
	}
	for _, entry := range pending {
		if err := queries.CreateSaleReturnItem(ctx, db.CreateSaleReturnItemParams{
			SaleReturnID: saleReturn.ID, SaleItemID: entry.item.ID,
			QuantityMilli: entry.quantity, RefundMinor: entry.lineRefund,
		}); err != nil {
			return domain.SaleReturn{}, err
		}
	}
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
	if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "sale_return", uuidString(saleReturn.ID),
		"Return for sale "+row.Number, lines); err != nil {
		return domain.SaleReturn{}, err
	}
	row.Status = status
	decorated, err := r.decorateSale(ctx, queries, row)
	if err != nil {
		return domain.SaleReturn{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.SaleReturn{}, err
	}
	return domain.SaleReturn{
		ID: uuidString(saleReturn.ID), SaleID: saleID, RefundKind: refundKind,
		RefundMinor: refund, Reason: reason, Sale: decorated,
	}, nil
}

func (r *Repository) SalesSummary(ctx context.Context, websiteID string) (domain.SalesSummary, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.SalesSummary{}, err
	}
	totals, err := r.queries.SalesSummaryTotals(ctx, websiteUUID)
	if err != nil {
		return domain.SalesSummary{}, err
	}
	byKindRows, err := r.queries.SalesByKind(ctx, websiteUUID)
	if err != nil {
		return domain.SalesSummary{}, err
	}
	openShifts, err := r.queries.CountOpenShifts(ctx, websiteUUID)
	if err != nil {
		return domain.SalesSummary{}, err
	}
	summary := domain.SalesSummary{
		SalesCount: int(totals.SalesCount), TotalMinor: totals.TotalMinor,
		DiscountMinor: totals.DiscountMinor, TaxMinor: totals.TaxMinor,
		COGSMinor: totals.CogsMinor, ByKind: map[string]int64{},
		OpenShifts: int(openShifts),
	}
	summary.GrossProfitMinor = summary.TotalMinor - summary.TaxMinor - summary.COGSMinor
	for _, row := range byKindRows {
		summary.ByKind[row.Kind] = row.TotalMinor
	}
	return summary, nil
}
