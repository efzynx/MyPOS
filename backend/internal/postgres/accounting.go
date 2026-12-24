package postgres

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) periodClosed(ctx context.Context, queries *db.Queries, websiteUUID pgtype.UUID, period string) (bool, error) {
	return queries.IsPeriodClosed(ctx, db.IsPeriodClosedParams{WebsiteID: websiteUUID, Period: period})
}

func (r *Repository) CreateManualJournal(ctx context.Context, websiteID, userID, memo string, lines []domain.JournalLine) (domain.JournalEntry, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	closed, err := r.periodClosed(ctx, queries, websiteUUID, time.Now().UTC().Format("2006-01"))
	if err != nil {
		return domain.JournalEntry{}, err
	}
	if closed {
		return domain.JournalEntry{}, repository.ErrConflict
	}
	entryID, err := addJournalTxReturning(ctx, queries, websiteUUID, userUUID, "manual", "", memo, lines)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	entry, err := r.journalByID(ctx, queries, entryID)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.JournalEntry{}, err
	}
	return entry, nil
}

func (r *Repository) journalByID(ctx context.Context, queries *db.Queries, entryID pgtype.UUID) (domain.JournalEntry, error) {
	rows, err := queries.ListJournalLines(ctx, []pgtype.UUID{entryID})
	if err != nil {
		return domain.JournalEntry{}, err
	}
	entry := domain.JournalEntry{ID: uuidString(entryID)}
	for _, row := range rows {
		entry.Lines = append(entry.Lines, domain.JournalLine{
			AccountCode: row.AccountCode, AccountName: row.AccountName,
			DebitMinor: row.DebitMinor, CreditMinor: row.CreditMinor,
		})
	}
	return entry, nil
}

func expense(row db.Expense) domain.Expense {
	value := domain.Expense{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		Category: row.Category, AccountCode: row.AccountCode,
		AmountMinor: row.AmountMinor, Note: row.Note, CreatedAt: row.CreatedAt.Time,
	}
	if row.ExpenseDate.Valid {
		value.ExpenseDate = row.ExpenseDate.Time.Format("2006-01-02")
	}
	return value
}

func (r *Repository) RecordExpense(ctx context.Context, websiteID, userID, category string, amountMinor int64, note, expenseDate string) (domain.Expense, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Expense{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Expense{}, err
	}
	code, name, ok := domain.ExpenseAccount(category)
	if !ok {
		return domain.Expense{}, repository.ErrConflict
	}
	date := time.Now().UTC()
	if expenseDate != "" {
		parsed, err := time.Parse("2006-01-02", expenseDate)
		if err != nil {
			return domain.Expense{}, repository.ErrConflict
		}
		date = parsed
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Expense{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	closed, err := r.periodClosed(ctx, queries, websiteUUID, date.Format("2006-01"))
	if err != nil {
		return domain.Expense{}, err
	}
	if closed {
		return domain.Expense{}, repository.ErrConflict
	}
	row, err := queries.CreateExpense(ctx, db.CreateExpenseParams{
		WebsiteID: websiteUUID, Category: category, AccountCode: code,
		AmountMinor: amountMinor, Note: note,
		ExpenseDate: pgtype.Date{Time: date, Valid: true}, CreatedBy: userUUID,
	})
	if err != nil {
		return domain.Expense{}, err
	}
	if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "expense", uuidString(row.ID),
		"Operating expense: "+category, []domain.JournalLine{
			{AccountCode: code, AccountName: name, DebitMinor: amountMinor},
			{AccountCode: "1100", AccountName: "Cash", CreditMinor: amountMinor},
		}); err != nil {
		return domain.Expense{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Expense{}, err
	}
	return expense(row), nil
}

func (r *Repository) Expenses(ctx context.Context, websiteID string, limit, offset int) ([]domain.Expense, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListExpenses(ctx, db.ListExpensesParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Expense, 0, len(rows))
	for _, row := range rows {
		out = append(out, expense(row))
	}
	return out, nil
}

func receivable(row db.Receivable) domain.Receivable {
	value := domain.Receivable{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		SaleID: uuidString(row.SaleID), CustomerName: row.CustomerName,
		AmountMinor: row.AmountMinor, PaidMinor: row.PaidMinor,
		CreatedAt: row.CreatedAt.Time,
	}
	if row.DueDate.Valid {
		value.DueDate = row.DueDate.Time.Format("2006-01-02")
	}
	value.RemainingMinor = value.AmountMinor - value.PaidMinor
	if value.RemainingMinor <= 0 {
		value.RemainingMinor = 0
		value.Status = "paid"
	} else if value.PaidMinor > 0 {
		value.Status = "partially_paid"
	} else {
		value.Status = "open"
	}
	return value
}

func (r *Repository) Receivables(ctx context.Context, websiteID string, limit, offset int) ([]domain.Receivable, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListReceivables(ctx, db.ListReceivablesParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Receivable, 0, len(rows))
	for _, row := range rows {
		out = append(out, receivable(row))
	}
	return out, nil
}

func (r *Repository) PayReceivable(ctx context.Context, websiteID, userID, receivableID string, amountMinor int64, note string) (domain.Receivable, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Receivable{}, err
	}
	receivableUUID, err := parseUUID(receivableID)
	if err != nil {
		return domain.Receivable{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Receivable{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Receivable{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	row, err := queries.GetReceivableForUpdate(ctx, db.GetReceivableForUpdateParams{ID: receivableUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Receivable{}, mapErr(err)
	}
	if amountMinor > row.AmountMinor-row.PaidMinor {
		return domain.Receivable{}, repository.ErrPaymentMismatch
	}
	if _, err := queries.CreateReceivablePayment(ctx, db.CreateReceivablePaymentParams{
		WebsiteID: websiteUUID, ReceivableID: receivableUUID,
		AmountMinor: amountMinor, Note: note, CreatedBy: userUUID,
	}); err != nil {
		return domain.Receivable{}, err
	}
	if err := queries.AddReceivablePayment(ctx, db.AddReceivablePaymentParams{ID: receivableUUID, PaidMinor: amountMinor}); err != nil {
		return domain.Receivable{}, err
	}
	if err := addJournalTx(ctx, queries, websiteUUID, userUUID, "receivable_payment", receivableID,
		"Receivable payment", []domain.JournalLine{
			{AccountCode: "1100", AccountName: "Cash", DebitMinor: amountMinor},
			{AccountCode: "1200", AccountName: "Accounts receivable", CreditMinor: amountMinor},
		}); err != nil {
		return domain.Receivable{}, err
	}
	row.PaidMinor += amountMinor
	if err := tx.Commit(ctx); err != nil {
		return domain.Receivable{}, err
	}
	return receivable(row), nil
}

func (r *Repository) Payables(ctx context.Context, websiteID string) ([]domain.Payable, error) {
	purchases, _, err := r.Purchases(ctx, websiteID, 200, 0)
	if err != nil {
		return nil, err
	}
	out := []domain.Payable{}
	for _, purchase := range purchases {
		if purchase.PayableMinor <= 0 {
			continue
		}
		payable := domain.Payable{
			PurchaseID: purchase.ID, Number: purchase.Number,
			SupplierName: purchase.SupplierName, AmountMinor: purchase.ReceivedValueMinor,
			PaidMinor: purchase.PaidMinor, RemainingMinor: purchase.PayableMinor,
			CreatedAt: purchase.CreatedAt,
		}
		if purchase.ExpectedAt != nil {
			payable.ExpectedDate = purchase.ExpectedAt.Format("2006-01-02")
		}
		out = append(out, payable)
	}
	return out, nil
}

func periodClose(row db.PeriodClose) domain.PeriodClose {
	value := domain.PeriodClose{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		Period: row.Period, ClosedAt: row.ClosedAt.Time,
		Closed: !row.ReopenedAt.Valid,
	}
	if row.ReopenedAt.Valid {
		reopened := row.ReopenedAt.Time
		value.ReopenedAt = &reopened
	}
	return value
}

func (r *Repository) ClosePeriod(ctx context.Context, websiteID, userID, period string) (domain.PeriodClose, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.PeriodClose{}, err
	}
	userUUID, _ := optionalUUID(userID)
	row, err := r.queries.UpsertPeriodClose(ctx, db.UpsertPeriodCloseParams{
		WebsiteID: websiteUUID, Period: period, ClosedBy: userUUID,
	})
	if err != nil {
		return domain.PeriodClose{}, mapErr(err)
	}
	return periodClose(row), nil
}

func (r *Repository) ReopenPeriod(ctx context.Context, websiteID, period string) (domain.PeriodClose, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.PeriodClose{}, err
	}
	row, err := r.queries.ReopenPeriodClose(ctx, db.ReopenPeriodCloseParams{WebsiteID: websiteUUID, Period: period})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PeriodClose{}, repository.ErrNotFound
		}
		return domain.PeriodClose{}, err
	}
	return periodClose(row), nil
}

func (r *Repository) PeriodCloses(ctx context.Context, websiteID string) ([]domain.PeriodClose, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListPeriodCloses(ctx, websiteUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PeriodClose, 0, len(rows))
	for _, row := range rows {
		out = append(out, periodClose(row))
	}
	return out, nil
}

func (r *Repository) AllJournals(ctx context.Context, websiteID string) ([]domain.JournalEntry, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListAllJournals(ctx, websiteUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.JournalEntry, 0, len(rows))
	for _, row := range rows {
		entry := domain.JournalEntry{
			ID: uuidString(row.ID), WebsiteID: websiteID,
			SourceType: row.SourceType, SourceID: row.SourceID,
			Memo: row.Memo, CreatedAt: row.CreatedAt.Time,
		}
		lines, err := r.queries.ListJournalLines(ctx, []pgtype.UUID{row.ID})
		if err != nil {
			return nil, err
		}
		for _, line := range lines {
			entry.Lines = append(entry.Lines, domain.JournalLine{
				AccountCode: line.AccountCode, AccountName: line.AccountName,
				DebitMinor: line.DebitMinor, CreditMinor: line.CreditMinor,
			})
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *Repository) AllSales(ctx context.Context, websiteID string) ([]domain.Sale, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListAllSales(ctx, websiteUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Sale, 0, len(rows))
	for _, row := range rows {
		decorated, err := r.decorateSale(ctx, r.queries, row)
		if err != nil {
			return nil, err
		}
		out = append(out, decorated)
	}
	return out, nil
}
