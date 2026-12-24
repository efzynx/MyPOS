package httpapi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

// reportRange parses from/to dates (YYYY-MM-DD) into a half-open UTC range.
func reportRange(r *http.Request) (time.Time, time.Time, error) {
	var from, to time.Time
	if value := r.URL.Query().Get("from"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return from, to, err
		}
		from = parsed
	}
	if value := r.URL.Query().Get("to"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return from, to, err
		}
		to = parsed.Add(24 * time.Hour)
	}
	return from, to, nil
}

func (a *API) reportData(w http.ResponseWriter, r *http.Request) (domain.Membership, []domain.Sale, []domain.JournalEntry, time.Time, time.Time, bool) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return membership, nil, nil, time.Time{}, time.Time{}, false
	}
	from, to, err := reportRange(r)
	if err != nil {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Dates must use YYYY-MM-DD")
		return membership, nil, nil, from, to, false
	}
	sales, err := a.repo.AllSales(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return membership, nil, nil, from, to, false
	}
	journals, err := a.repo.AllJournals(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return membership, nil, nil, from, to, false
	}
	return membership, sales, journals, from, to, true
}

func (a *API) salesReport(w http.ResponseWriter, r *http.Request) {
	_, sales, journals, from, to, ok := a.reportData(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, domain.ComputeSalesReport(sales, journals, from, to))
}

func (a *API) profitLoss(w http.ResponseWriter, r *http.Request) {
	_, _, journals, from, to, ok := a.reportData(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, domain.ComputeProfitLoss(journals, from, to))
}

func (a *API) cashFlow(w http.ResponseWriter, r *http.Request) {
	_, _, journals, from, to, ok := a.reportData(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, domain.ComputeCashFlow(journals, from, to))
}

func (a *API) chartOfAccounts(w http.ResponseWriter, r *http.Request) {
	_, _, journals, _, _, ok := a.reportData(w, r)
	if !ok {
		return
	}
	balances := domain.AccountBalances(journals)
	debit, credit := int64(0), int64(0)
	for _, balance := range balances {
		debit += balance.DebitMinor
		credit += balance.CreditMinor
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": balances, "total_debit_minor": debit,
		"total_credit_minor": credit, "balanced": debit == credit,
	})
}

func (a *API) ownerDashboard(w http.ResponseWriter, r *http.Request) {
	membership, sales, journals, from, to, ok := a.reportData(w, r)
	if !ok {
		return
	}
	if from.IsZero() && to.IsZero() {
		now := time.Now().UTC()
		from = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		to = from.Add(24 * time.Hour)
	}
	salesReport := domain.ComputeSalesReport(sales, journals, from, to)
	profitLoss := domain.ComputeProfitLoss(journals, from, to)
	cash := domain.ComputeCashFlow(journals, time.Time{}, time.Time{})
	receivables, err := a.repo.Receivables(r.Context(), membership.WebsiteID, 500, 0)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	receivableTotal := int64(0)
	overdue := 0
	today := time.Now().UTC().Format("2006-01-02")
	for _, receivable := range receivables {
		receivableTotal += receivable.RemainingMinor
		if receivable.RemainingMinor > 0 && receivable.DueDate != "" && receivable.DueDate < today {
			overdue++
		}
	}
	payables, err := a.repo.Payables(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	payableTotal := int64(0)
	for _, payable := range payables {
		payableTotal += payable.RemainingMinor
	}
	summary, err := a.repo.InventorySummary(r.Context(), membership.WebsiteID, a.lowThresholdMilli(r, membership.WebsiteID))
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	openShifts := 0
	if shifts, err := a.repo.Shifts(r.Context(), membership.WebsiteID, 100, 0); err == nil {
		for _, shift := range shifts {
			if shift.Status == "open" {
				openShifts++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sales": salesReport, "profit_loss": profitLoss,
		"cash_balance_minor": cash.ClosingMinor,
		"receivables_minor":  receivableTotal, "overdue_receivables": overdue,
		"payables_minor":        payableTotal,
		"inventory_value_minor": summary.TotalValueMinor,
		"low_stock_count":       summary.LowStockCount,
		"out_of_stock_count":    summary.OutOfStockCount,
		"open_shifts":           openShifts,
	})
}

func writeCSV(w http.ResponseWriter, filename string, rows [][]string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	writer := csv.NewWriter(w)
	for _, row := range rows {
		_ = writer.Write(row)
	}
	writer.Flush()
}

func (a *API) salesReportCSV(w http.ResponseWriter, r *http.Request) {
	_, sales, journals, from, to, ok := a.reportData(w, r)
	if !ok {
		return
	}
	report := domain.ComputeSalesReport(sales, journals, from, to)
	rows := [][]string{{"metric", "amount_minor"}}
	add := func(name string, value int64) {
		rows = append(rows, []string{name, strconv.FormatInt(value, 10)})
	}
	add("transactions", int64(report.Transactions))
	add("gross", report.GrossMinor)
	add("discount", report.DiscountMinor)
	add("returns", report.ReturnsMinor)
	add("tax", report.TaxMinor)
	add("service_charge", report.ServiceChargeMinor)
	add("net_revenue", report.NetRevenueMinor)
	add("cogs", report.COGSMinor)
	add("gross_profit", report.GrossProfitMinor)
	add("average_basket", report.AverageBasketMinor)
	kinds := make([]string, 0, len(report.ByPaymentKind))
	for kind := range report.ByPaymentKind {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	for _, kind := range kinds {
		add("payment_"+kind, report.ByPaymentKind[kind])
	}
	writeCSV(w, "sales-report.csv", rows)
}

func (a *API) createManualJournal(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Memo  string               `json:"memo"`
		Lines []domain.JournalLine `json:"lines"`
	}](a, w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(req.Memo) == "" || len(req.Lines) < 2 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A memo and at least two lines are required")
		return
	}
	debit, credit := int64(0), int64(0)
	known := map[string]string{}
	for _, account := range domain.StandardAccounts() {
		known[account.AccountCode] = account.AccountName
	}
	for i, line := range req.Lines {
		name, exists := known[line.AccountCode]
		if !exists || line.DebitMinor < 0 || line.CreditMinor < 0 ||
			(line.DebitMinor == 0) == (line.CreditMinor == 0) {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Each line needs a known account and exactly one of debit or credit")
			return
		}
		req.Lines[i].AccountName = name
		debit += line.DebitMinor
		credit += line.CreditMinor
	}
	if debit == 0 || debit != credit {
		a.writeError(w, r, http.StatusUnprocessableEntity, "journal_not_balanced", "Total debit must equal total credit")
		return
	}
	entry, err := a.repo.CreateManualJournal(r.Context(), membership.WebsiteID, currentUser(r).ID, strings.TrimSpace(req.Memo), req.Lines)
	if err != nil {
		a.writeRepoError(w, r, err, "period_closed", "The current period is closed")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "journal.manual", "journal_entry", entry.ID)
	writeJSON(w, http.StatusCreated, entry)
}

func (a *API) recordExpense(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Category    string `json:"category"`
		AmountMinor int64  `json:"amount_minor"`
		Note        string `json:"note"`
		ExpenseDate string `json:"expense_date"`
	}](a, w, r)
	if !ok {
		return
	}
	if _, _, valid := domain.ExpenseAccount(req.Category); !valid || req.AmountMinor <= 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A valid category and a positive amount are required")
		return
	}
	if req.ExpenseDate != "" {
		if _, err := time.Parse("2006-01-02", req.ExpenseDate); err != nil {
			a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Expense date must use YYYY-MM-DD")
			return
		}
	}
	expense, err := a.repo.RecordExpense(r.Context(), membership.WebsiteID, currentUser(r).ID, req.Category, req.AmountMinor, req.Note, req.ExpenseDate)
	if err != nil {
		a.writeRepoError(w, r, err, "period_closed", "That period is closed")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "expense.record", "expense", expense.ID)
	writeJSON(w, http.StatusCreated, expense)
}

func (a *API) listExpenses(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	expenses, err := a.repo.Expenses(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": expenses})
}

func (a *API) listReceivables(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	receivables, err := a.repo.Receivables(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	payables, err := a.repo.Payables(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"receivables": receivables, "payables": payables})
}

func (a *API) payReceivable(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		AmountMinor int64  `json:"amount_minor"`
		Note        string `json:"note"`
	}](a, w, r)
	if !ok {
		return
	}
	if req.AmountMinor <= 0 {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A positive amount is required")
		return
	}
	receivable, err := a.repo.PayReceivable(r.Context(), membership.WebsiteID, currentUser(r).ID, r.PathValue("receivable_id"), req.AmountMinor, req.Note)
	if errors.Is(err, repository.ErrPaymentMismatch) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "payment_exceeds_remaining", "Payment cannot exceed the remaining receivable")
		return
	}
	if err != nil {
		a.writeRepoError(w, r, err, "receivable_not_found", "Receivable was not found")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "receivable.pay", "receivable", receivable.ID)
	writeJSON(w, http.StatusOK, receivable)
}

func validPeriod(period string) bool {
	if len(period) != 7 || period[4] != '-' {
		return false
	}
	_, err := time.Parse("2006-01", period)
	return err == nil
}

func (a *API) closePeriod(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Period string `json:"period"`
	}](a, w, r)
	if !ok {
		return
	}
	if !validPeriod(req.Period) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Period must use YYYY-MM")
		return
	}
	close, err := a.repo.ClosePeriod(r.Context(), membership.WebsiteID, currentUser(r).ID, req.Period)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "period.close", "period_close", close.ID)
	writeJSON(w, http.StatusOK, close)
}

func (a *API) reopenPeriod(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Period string `json:"period"`
	}](a, w, r)
	if !ok {
		return
	}
	if !validPeriod(req.Period) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Period must use YYYY-MM")
		return
	}
	close, err := a.repo.ReopenPeriod(r.Context(), membership.WebsiteID, req.Period)
	if err != nil {
		a.writeRepoError(w, r, err, "period_not_closed", "That period is not closed")
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "period.reopen", "period_close", close.ID)
	writeJSON(w, http.StatusOK, close)
}

func (a *API) listPeriodCloses(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	closes, err := a.repo.PeriodCloses(r.Context(), membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": closes})
}
