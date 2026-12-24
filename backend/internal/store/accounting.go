package store

import (
	"context"
	"sort"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (s *Store) periodClosedLocked(websiteID, period string) bool {
	for _, close := range s.periodCloses {
		if close.WebsiteID == websiteID && close.Period == period && close.Closed {
			return true
		}
	}
	return false
}

func (s *Store) CreateManualJournal(_ context.Context, websiteID, userID, memo string, lines []domain.JournalLine) (domain.JournalEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	if s.periodClosedLocked(websiteID, time.Now().UTC().Format("2006-01")) {
		return domain.JournalEntry{}, repository.ErrConflict
	}
	id := s.nextID("jrn")
	s.addJournalLocked(websiteID, userID, "manual", id, memo, lines)
	return s.journals[len(s.journals)-1], nil
}

func (s *Store) RecordExpense(_ context.Context, websiteID, userID, category string, amountMinor int64, note, expenseDate string) (domain.Expense, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	code, name, ok := domain.ExpenseAccount(category)
	if !ok {
		return domain.Expense{}, repository.ErrConflict
	}
	if expenseDate == "" {
		expenseDate = time.Now().UTC().Format("2006-01-02")
	}
	if len(expenseDate) >= 7 && s.periodClosedLocked(websiteID, expenseDate[:7]) {
		return domain.Expense{}, repository.ErrConflict
	}
	expense := domain.Expense{
		ID: s.nextID("exp"), WebsiteID: websiteID, Category: category,
		AccountCode: code, AmountMinor: amountMinor, Note: note,
		ExpenseDate: expenseDate, CreatedAt: time.Now().UTC(),
	}
	s.expenses = append(s.expenses, expense)
	s.addJournalLocked(websiteID, userID, "expense", expense.ID, "Operating expense: "+category,
		[]domain.JournalLine{
			{AccountCode: code, AccountName: name, DebitMinor: amountMinor},
			{AccountCode: "1100", AccountName: "Cash", CreditMinor: amountMinor},
		})
	return expense, nil
}

func (s *Store) Expenses(_ context.Context, websiteID string, limit, offset int) ([]domain.Expense, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Expense{}
	for _, expense := range s.expenses {
		if expense.WebsiteID == websiteID {
			out = append(out, expense)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func decorateReceivable(receivable domain.Receivable) domain.Receivable {
	receivable.RemainingMinor = receivable.AmountMinor - receivable.PaidMinor
	if receivable.RemainingMinor <= 0 {
		receivable.RemainingMinor = 0
		receivable.Status = "paid"
	} else if receivable.PaidMinor > 0 {
		receivable.Status = "partially_paid"
	} else {
		receivable.Status = "open"
	}
	return receivable
}

func (s *Store) Receivables(_ context.Context, websiteID string, limit, offset int) ([]domain.Receivable, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Receivable{}
	for _, receivable := range s.receivables {
		if receivable.WebsiteID == websiteID {
			out = append(out, decorateReceivable(receivable))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) PayReceivable(_ context.Context, websiteID, userID, receivableID string, amountMinor int64, note string) (domain.Receivable, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureInventoryMaps()
	for i, receivable := range s.receivables {
		if receivable.ID != receivableID || receivable.WebsiteID != websiteID {
			continue
		}
		if amountMinor > receivable.AmountMinor-receivable.PaidMinor {
			return domain.Receivable{}, repository.ErrPaymentMismatch
		}
		s.receivables[i].PaidMinor += amountMinor
		s.addJournalLocked(websiteID, userID, "receivable_payment", receivableID, "Receivable payment",
			[]domain.JournalLine{
				{AccountCode: "1100", AccountName: "Cash", DebitMinor: amountMinor},
				{AccountCode: "1200", AccountName: "Accounts receivable", CreditMinor: amountMinor},
			})
		return decorateReceivable(s.receivables[i]), nil
	}
	return domain.Receivable{}, repository.ErrNotFound
}

func (s *Store) Payables(_ context.Context, websiteID string) ([]domain.Payable, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Payable{}
	for _, raw := range s.purchases {
		purchase := s.decoratePurchase(raw)
		if purchase.WebsiteID != websiteID || purchase.PayableMinor <= 0 {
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
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) ClosePeriod(_ context.Context, websiteID, userID, period string) (domain.PeriodClose, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, close := range s.periodCloses {
		if close.WebsiteID == websiteID && close.Period == period {
			s.periodCloses[i].Closed = true
			s.periodCloses[i].ClosedAt = time.Now().UTC()
			s.periodCloses[i].ReopenedAt = nil
			return s.periodCloses[i], nil
		}
	}
	close := domain.PeriodClose{
		ID: s.nextID("per"), WebsiteID: websiteID, Period: period,
		ClosedAt: time.Now().UTC(), Closed: true,
	}
	s.periodCloses = append(s.periodCloses, close)
	return close, nil
}

func (s *Store) ReopenPeriod(_ context.Context, websiteID, period string) (domain.PeriodClose, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, close := range s.periodCloses {
		if close.WebsiteID == websiteID && close.Period == period && close.Closed {
			now := time.Now().UTC()
			s.periodCloses[i].Closed = false
			s.periodCloses[i].ReopenedAt = &now
			return s.periodCloses[i], nil
		}
	}
	return domain.PeriodClose{}, repository.ErrNotFound
}

func (s *Store) PeriodCloses(_ context.Context, websiteID string) ([]domain.PeriodClose, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.PeriodClose{}
	for _, close := range s.periodCloses {
		if close.WebsiteID == websiteID {
			out = append(out, close)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Period > out[j].Period })
	return out, nil
}

func (s *Store) AllJournals(_ context.Context, websiteID string) ([]domain.JournalEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.JournalEntry{}
	for _, entry := range s.journals {
		if entry.WebsiteID == websiteID {
			out = append(out, entry)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) AllSales(_ context.Context, websiteID string) ([]domain.Sale, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Sale{}
	for _, sale := range s.sales {
		if sale.WebsiteID == websiteID {
			out = append(out, sale)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
