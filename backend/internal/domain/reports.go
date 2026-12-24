package domain

import (
	"sort"
	"strings"
	"time"
)

// ExpenseAccount maps an operating expense category to its ledger account.
func ExpenseAccount(category string) (string, string, bool) {
	switch category {
	case "salary":
		return "6100", "Salary expense", true
	case "rent":
		return "6200", "Rent expense", true
	case "utilities":
		return "6300", "Utilities expense", true
	case "transport":
		return "6400", "Transport expense", true
	case "other":
		return "6900", "Other operating expense", true
	}
	return "", "", false
}

// StandardAccounts is the template chart of accounts. Balances come from
// journal lines, so accounts without activity report zero.
func StandardAccounts() []AccountBalance {
	accounts := []struct{ code, name string }{
		{"1100", "Cash"}, {"1110", "Non-cash clearing"}, {"1200", "Accounts receivable"},
		{"1300", "Inventory"}, {"2100", "Accounts payable"}, {"2200", "Tax and service payable"},
		{"3100", "Owner capital"}, {"4100", "Sales revenue"}, {"5100", "Cost of goods sold"},
		{"5200", "Waste expense"}, {"5300", "Inventory adjustment"},
		{"6100", "Salary expense"}, {"6200", "Rent expense"}, {"6300", "Utilities expense"},
		{"6400", "Transport expense"}, {"6900", "Other operating expense"},
	}
	out := make([]AccountBalance, 0, len(accounts))
	for _, account := range accounts {
		out = append(out, AccountBalance{AccountCode: account.code, AccountName: account.name})
	}
	return out
}

func InRange(at time.Time, from, to time.Time) bool {
	if !from.IsZero() && at.Before(from) {
		return false
	}
	if !to.IsZero() && !at.Before(to) {
		return false
	}
	return true
}

// AccountBalances aggregates journal lines into a trial balance.
func AccountBalances(journals []JournalEntry) []AccountBalance {
	balances := map[string]*AccountBalance{}
	for _, account := range StandardAccounts() {
		copy := account
		balances[account.AccountCode] = &copy
	}
	for _, entry := range journals {
		for _, line := range entry.Lines {
			balance, ok := balances[line.AccountCode]
			if !ok {
				balance = &AccountBalance{AccountCode: line.AccountCode, AccountName: line.AccountName}
				balances[line.AccountCode] = balance
			}
			balance.DebitMinor += line.DebitMinor
			balance.CreditMinor += line.CreditMinor
		}
	}
	out := make([]AccountBalance, 0, len(balances))
	for _, balance := range balances {
		balance.BalanceMinor = balance.DebitMinor - balance.CreditMinor
		out = append(out, *balance)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AccountCode < out[j].AccountCode })
	return out
}

type SalesReport struct {
	From               string           `json:"from,omitempty"`
	To                 string           `json:"to,omitempty"`
	Transactions       int              `json:"transactions"`
	ItemsSoldMilli     int64            `json:"items_sold_milli"`
	GrossMinor         int64            `json:"gross_minor"`
	DiscountMinor      int64            `json:"discount_minor"`
	ReturnsMinor       int64            `json:"returns_minor"`
	TaxMinor           int64            `json:"tax_minor"`
	ServiceChargeMinor int64            `json:"service_charge_minor"`
	NetRevenueMinor    int64            `json:"net_revenue_minor"`
	COGSMinor          int64            `json:"cogs_minor"`
	GrossProfitMinor   int64            `json:"gross_profit_minor"`
	AverageBasketMinor int64            `json:"average_basket_minor"`
	ByPaymentKind      map[string]int64 `json:"by_payment_kind"`
	ByCashier          map[string]int64 `json:"by_cashier"`
	TopProducts        []TopProduct     `json:"top_products"`
}

type TopProduct struct {
	ProductName   string `json:"product_name"`
	QuantityMilli int64  `json:"quantity_milli"`
	RevenueMinor  int64  `json:"revenue_minor"`
}

// ComputeSalesReport derives the sales report from sale snapshots, so tax
// collected is never counted as revenue and COGS uses transaction snapshots.
// Returns are read from return journals, which reverse revenue.
func ComputeSalesReport(sales []Sale, journals []JournalEntry, from, to time.Time) SalesReport {
	report := SalesReport{
		ByPaymentKind: map[string]int64{},
		ByCashier:     map[string]int64{},
	}
	if !from.IsZero() {
		report.From = from.Format("2006-01-02")
	}
	if !to.IsZero() {
		report.To = to.Add(-24 * time.Hour).Format("2006-01-02")
	}
	products := map[string]*TopProduct{}
	totalCollected := int64(0)
	for _, sale := range sales {
		if sale.Status == "voided" || !InRange(sale.CreatedAt, from, to) {
			continue
		}
		report.Transactions++
		report.GrossMinor += sale.SubtotalMinor
		report.DiscountMinor += sale.DiscountMinor
		report.TaxMinor += sale.TaxMinor
		report.ServiceChargeMinor += sale.ServiceChargeMinor
		report.COGSMinor += sale.COGSMinor
		totalCollected += sale.TotalMinor
		report.ByCashier[sale.CashierName] += sale.TotalMinor
		for _, payment := range sale.Payments {
			report.ByPaymentKind[payment.Kind] += payment.AmountMinor
		}
		for _, item := range sale.Items {
			report.ItemsSoldMilli += item.QuantityMilli
			top, ok := products[item.ProductName]
			if !ok {
				top = &TopProduct{ProductName: item.ProductName}
				products[item.ProductName] = top
			}
			top.QuantityMilli += item.QuantityMilli
			top.RevenueMinor += item.LineTotalMinor
		}
	}
	for _, entry := range journals {
		if entry.SourceType != "sale_return" || !InRange(entry.CreatedAt, from, to) {
			continue
		}
		for _, line := range entry.Lines {
			if strings.HasPrefix(line.AccountCode, "41") {
				report.ReturnsMinor += line.DebitMinor - line.CreditMinor
			}
			if line.AccountCode == "5100" {
				report.COGSMinor -= line.CreditMinor - line.DebitMinor
			}
		}
	}
	report.NetRevenueMinor = report.GrossMinor - report.DiscountMinor - report.ReturnsMinor
	report.GrossProfitMinor = report.NetRevenueMinor - report.COGSMinor
	if report.Transactions > 0 {
		report.AverageBasketMinor = totalCollected / int64(report.Transactions)
	}
	for _, top := range products {
		report.TopProducts = append(report.TopProducts, *top)
	}
	sort.Slice(report.TopProducts, func(i, j int) bool {
		return report.TopProducts[i].RevenueMinor > report.TopProducts[j].RevenueMinor
	})
	if len(report.TopProducts) > 10 {
		report.TopProducts = report.TopProducts[:10]
	}
	if report.TopProducts == nil {
		report.TopProducts = []TopProduct{}
	}
	return report
}

type ProfitLoss struct {
	From                  string           `json:"from,omitempty"`
	To                    string           `json:"to,omitempty"`
	RevenueMinor          int64            `json:"revenue_minor"`
	COGSMinor             int64            `json:"cogs_minor"`
	GrossProfitMinor      int64            `json:"gross_profit_minor"`
	WasteMinor            int64            `json:"waste_minor"`
	AdjustmentMinor       int64            `json:"adjustment_minor"`
	ExpensesByCategory    map[string]int64 `json:"expenses_by_category"`
	OperatingExpenseMinor int64            `json:"operating_expense_minor"`
	NetProfitMinor        int64            `json:"net_profit_minor"`
}

// ComputeProfitLoss reads revenue and expense accounts from journals, so it
// reconciles with the ledger by construction.
func ComputeProfitLoss(journals []JournalEntry, from, to time.Time) ProfitLoss {
	report := ProfitLoss{ExpensesByCategory: map[string]int64{}}
	if !from.IsZero() {
		report.From = from.Format("2006-01-02")
	}
	if !to.IsZero() {
		report.To = to.Add(-24 * time.Hour).Format("2006-01-02")
	}
	for _, entry := range journals {
		if !InRange(entry.CreatedAt, from, to) {
			continue
		}
		for _, line := range entry.Lines {
			net := line.DebitMinor - line.CreditMinor
			switch {
			case strings.HasPrefix(line.AccountCode, "41"):
				report.RevenueMinor -= net
			case line.AccountCode == "5100":
				report.COGSMinor += net
			case line.AccountCode == "5200":
				report.WasteMinor += net
			case line.AccountCode == "5300":
				report.AdjustmentMinor += net
			case strings.HasPrefix(line.AccountCode, "6"):
				report.OperatingExpenseMinor += net
				report.ExpensesByCategory[line.AccountName] += net
			}
		}
	}
	report.GrossProfitMinor = report.RevenueMinor - report.COGSMinor
	report.NetProfitMinor = report.GrossProfitMinor - report.WasteMinor -
		report.AdjustmentMinor - report.OperatingExpenseMinor
	return report
}

type CashFlow struct {
	From         string           `json:"from,omitempty"`
	To           string           `json:"to,omitempty"`
	OpeningMinor int64            `json:"opening_minor"`
	InflowMinor  int64            `json:"inflow_minor"`
	OutflowMinor int64            `json:"outflow_minor"`
	ClosingMinor int64            `json:"closing_minor"`
	BySource     map[string]int64 `json:"by_source"`
}

// ComputeCashFlow tracks the cash account only: credit sales and supplier
// credit become cash when they are settled, not when they are recorded.
func ComputeCashFlow(journals []JournalEntry, from, to time.Time) CashFlow {
	report := CashFlow{BySource: map[string]int64{}}
	if !from.IsZero() {
		report.From = from.Format("2006-01-02")
	}
	if !to.IsZero() {
		report.To = to.Add(-24 * time.Hour).Format("2006-01-02")
	}
	for _, entry := range journals {
		for _, line := range entry.Lines {
			if line.AccountCode != "1100" {
				continue
			}
			net := line.DebitMinor - line.CreditMinor
			if !from.IsZero() && entry.CreatedAt.Before(from) {
				report.OpeningMinor += net
				continue
			}
			if !InRange(entry.CreatedAt, from, to) {
				continue
			}
			if net > 0 {
				report.InflowMinor += net
			} else {
				report.OutflowMinor -= net
			}
			report.BySource[entry.SourceType] += net
		}
	}
	report.ClosingMinor = report.OpeningMinor + report.InflowMinor - report.OutflowMinor
	return report
}
