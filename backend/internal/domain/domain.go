package domain

import (
	"encoding/json"
	"time"
)

type Role string

const (
	RoleOwner          Role = "owner"
	RoleWarehouseAdmin Role = "warehouse_admin"
	RoleCashier        Role = "cashier"
)

func (r Role) CanManageMasterData() bool {
	return r == RoleOwner || r == RoleWarehouseAdmin
}

type Website struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Currency string `json:"currency"`
	Timezone string `json:"timezone"`
	Locale   string `json:"locale"`
	Active   bool   `json:"active"`
}

type Brand struct {
	WebsiteID     string `json:"website_id"`
	Name          string `json:"name"`
	Initials      string `json:"initials"`
	Tagline       string `json:"tagline"`
	AccentColor   string `json:"accent_color"`
	Address       string `json:"address"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	ReceiptHeader string `json:"receipt_header"`
	ReceiptFooter string `json:"receipt_footer"`
}

type User struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Locale string `json:"locale"`
}

type WebsiteUser struct {
	User
	Role   Role `json:"role"`
	Active bool `json:"active"`
}

type WebsiteSettings struct {
	WebsiteID               string `json:"website_id"`
	TaxEnabled              bool   `json:"tax_enabled"`
	TaxRateBps              int    `json:"tax_rate_bps"`
	ServiceChargeEnabled    bool   `json:"service_charge_enabled"`
	ServiceChargeBps        int    `json:"service_charge_bps"`
	RoundingMinor           int64  `json:"rounding_minor"`
	AllowNegativeStock      bool   `json:"allow_negative_stock"`
	LowStockThreshold       int    `json:"low_stock_threshold"`
	RequireShift            bool   `json:"require_shift"`
	TransactionNumberFormat string `json:"transaction_number_format"`
	ReceiptCopies           int    `json:"receipt_copies"`
}

func DefaultWebsiteSettings(websiteID string) WebsiteSettings {
	return WebsiteSettings{
		WebsiteID: websiteID, TaxRateBps: 1100, LowStockThreshold: 5,
		RequireShift: true, TransactionNumberFormat: "{yyyy}{mm}{dd}-{seq:5}",
		ReceiptCopies: 1,
	}
}

type PaymentMethod struct {
	ID        string `json:"id"`
	WebsiteID string `json:"website_id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Active    bool   `json:"active"`
}

type Membership struct {
	WebsiteID string `json:"website_id"`
	UserID    string `json:"user_id"`
	Role      Role   `json:"role"`
	// WebsiteActive is false for an archived website.
	WebsiteActive bool `json:"website_active"`
}

type Category struct {
	ID        string `json:"id"`
	WebsiteID string `json:"website_id"`
	Name      string `json:"name"`
}

type Unit struct {
	ID        string `json:"id"`
	WebsiteID string `json:"website_id"`
	Name      string `json:"name"`
	Symbol    string `json:"symbol"`
}

type Supplier struct {
	ID        string `json:"id"`
	WebsiteID string `json:"website_id"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
}

type Product struct {
	ID         string `json:"id"`
	WebsiteID  string `json:"website_id"`
	CategoryID string `json:"category_id,omitempty"`
	UnitID     string `json:"unit_id,omitempty"`
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	PriceMinor int64  `json:"price_minor"`
	CostMinor  int64  `json:"cost_minor"`
	TrackStock bool   `json:"track_stock"`
	Active     bool   `json:"active"`
}

type RawMaterial struct {
	ID        string `json:"id"`
	WebsiteID string `json:"website_id"`
	UnitID    string `json:"unit_id,omitempty"`
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	CostMinor int64  `json:"cost_minor"`
	Active    bool   `json:"active"`
}

type BrandPreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AccentColor string `json:"accent_color"`
}

func BrandPresets() []BrandPreset {
	return []BrandPreset{
		{ID: "mypos-emerald", Name: "MyPOS", AccentColor: "#087f5b"},
		{ID: "mypos-blue", Name: "MyPOS Blue", AccentColor: "#175cd3"},
		{ID: "mypos-graphite", Name: "MyPOS Graphite", AccentColor: "#3f4a46"},
		{ID: "mypos-terracotta", Name: "MyPOS Terracotta", AccentColor: "#b54708"},
		{ID: "brand-netral", Name: "Brand Netral", AccentColor: "#6941c6"},
	}
}

type AuthUser struct {
	User
	PasswordHash string
	Active       bool
}

type Session struct {
	ID                       string     `json:"id"`
	UserID                   string     `json:"user_id"`
	RefreshTokenHash         string     `json:"-"`
	PreviousRefreshTokenHash string     `json:"-"`
	UserAgent                string     `json:"user_agent"`
	ExpiresAt                time.Time  `json:"expires_at"`
	RevokedAt                *time.Time `json:"revoked_at,omitempty"`
	CreatedAt                time.Time  `json:"created_at"`
}

func (s Session) ActiveAt(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.ExpiresAt)
}

// Quantities use milli-units so fractional stock (for example 1.5 kg)
// stays in integers: 1500 means 1.5 units. Money stays in minor units.

type StockBalance struct {
	WebsiteID        string `json:"website_id"`
	ItemType         string `json:"item_type"`
	ItemID           string `json:"item_id"`
	ItemName         string `json:"item_name"`
	SKU              string `json:"sku"`
	QuantityMilli    int64  `json:"quantity_milli"`
	AverageCostMinor int64  `json:"average_cost_minor"`
	ValueMinor       int64  `json:"value_minor"`
	LowStock         bool   `json:"low_stock"`
}

type StockMovement struct {
	ID                 string    `json:"id"`
	WebsiteID          string    `json:"website_id"`
	ItemType           string    `json:"item_type"`
	ItemID             string    `json:"item_id"`
	ItemName           string    `json:"item_name"`
	MovementType       string    `json:"movement_type"`
	QuantityDeltaMilli int64     `json:"quantity_delta_milli"`
	BalanceBeforeMilli int64     `json:"balance_before_milli"`
	BalanceAfterMilli  int64     `json:"balance_after_milli"`
	UnitCostMinor      int64     `json:"unit_cost_minor"`
	ValueMinor         int64     `json:"value_minor"`
	SourceType         string    `json:"source_type"`
	SourceID           string    `json:"source_id"`
	Reason             string    `json:"reason"`
	CreatedBy          string    `json:"created_by"`
	CreatedAt          time.Time `json:"created_at"`
}

type StockBatch struct {
	ID            string `json:"id"`
	WebsiteID     string `json:"website_id"`
	ItemType      string `json:"item_type"`
	ItemID        string `json:"item_id"`
	BatchCode     string `json:"batch_code"`
	ExpiresAt     string `json:"expires_at,omitempty"`
	QuantityMilli int64  `json:"quantity_milli"`
}

type PurchaseItem struct {
	ID                    string `json:"id"`
	PurchaseID            string `json:"purchase_id"`
	ItemType              string `json:"item_type"`
	ItemID                string `json:"item_id"`
	ItemName              string `json:"item_name"`
	QuantityOrderedMilli  int64  `json:"quantity_ordered_milli"`
	QuantityReceivedMilli int64  `json:"quantity_received_milli"`
	UnitCostMinor         int64  `json:"unit_cost_minor"`
}

type Purchase struct {
	ID                 string         `json:"id"`
	WebsiteID          string         `json:"website_id"`
	SupplierID         string         `json:"supplier_id"`
	SupplierName       string         `json:"supplier_name"`
	Number             string         `json:"number"`
	Status             string         `json:"status"`
	OrderedAt          time.Time      `json:"ordered_at"`
	ExpectedAt         *time.Time     `json:"expected_at,omitempty"`
	DiscountMinor      int64          `json:"discount_minor"`
	TaxMinor           int64          `json:"tax_minor"`
	ShippingMinor      int64          `json:"shipping_minor"`
	SubtotalMinor      int64          `json:"subtotal_minor"`
	TotalMinor         int64          `json:"total_minor"`
	ReceivedValueMinor int64          `json:"received_value_minor"`
	PaidMinor          int64          `json:"paid_minor"`
	PayableMinor       int64          `json:"payable_minor"`
	Note               string         `json:"note"`
	Items              []PurchaseItem `json:"items,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
}

type ReceiveItem struct {
	PurchaseItemID string `json:"purchase_item_id"`
	QuantityMilli  int64  `json:"quantity_milli"`
	BatchCode      string `json:"batch_code"`
	ExpiresAt      string `json:"expires_at"`
}

type PurchaseReceipt struct {
	ID                 string   `json:"id"`
	PurchaseID         string   `json:"purchase_id"`
	ReceivedValueMinor int64    `json:"received_value_minor"`
	Purchase           Purchase `json:"purchase"`
	Replayed           bool     `json:"replayed"`
}

type PurchasePayment struct {
	ID              string    `json:"id"`
	PurchaseID      string    `json:"purchase_id"`
	PaymentMethodID string    `json:"payment_method_id,omitempty"`
	AmountMinor     int64     `json:"amount_minor"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"created_at"`
}

type JournalLine struct {
	AccountCode string `json:"account_code"`
	AccountName string `json:"account_name"`
	DebitMinor  int64  `json:"debit_minor"`
	CreditMinor int64  `json:"credit_minor"`
}

type JournalEntry struct {
	ID         string        `json:"id"`
	WebsiteID  string        `json:"website_id"`
	SourceType string        `json:"source_type"`
	SourceID   string        `json:"source_id"`
	Memo       string        `json:"memo"`
	Lines      []JournalLine `json:"lines"`
	CreatedAt  time.Time     `json:"created_at"`
}

type InventorySummary struct {
	TotalValueMinor  int64           `json:"total_value_minor"`
	LowStockCount    int             `json:"low_stock_count"`
	OutOfStockCount  int             `json:"out_of_stock_count"`
	PendingPurchases int             `json:"pending_purchases"`
	PayableMinor     int64           `json:"payable_minor"`
	ExpiringBatches  []StockBatch    `json:"expiring_batches"`
	RecentMovements  []StockMovement `json:"recent_movements"`
	LowStockItems    []StockBalance  `json:"low_stock_items"`
}

// LineValueMinor converts a milli quantity at a unit cost into minor
// units, rounding half up for positive values.
func LineValueMinor(quantityMilli, unitCostMinor int64) int64 {
	value := quantityMilli * unitCostMinor
	if value >= 0 {
		return (value + 500) / 1000
	}
	return (value - 500) / 1000
}

// AllocatedUnitCost spreads purchase-level extra costs (tax and shipping
// minus discount) across items in proportion to their ordered value, so
// inventory carries the landed cost. The result is a unit cost in minor.
func AllocatedUnitCost(item PurchaseItem, subtotalMinor, extraMinor int64) int64 {
	if item.QuantityOrderedMilli <= 0 {
		return item.UnitCostMinor
	}
	itemValue := LineValueMinor(item.QuantityOrderedMilli, item.UnitCostMinor)
	allocated := int64(0)
	if subtotalMinor > 0 {
		allocated = extraMinor * itemValue / subtotalMinor
	}
	totalValue := itemValue + allocated
	if totalValue < 0 {
		totalValue = 0
	}
	return totalValue * 1000 / item.QuantityOrderedMilli
}

// MovingAverageCost returns the new average unit cost after receiving
// quantity at the given unit cost into an existing balance.
func MovingAverageCost(balanceQuantityMilli, balanceAverageCostMinor, receivedQuantityMilli, receivedUnitCostMinor int64) int64 {
	if balanceQuantityMilli <= 0 {
		return receivedUnitCostMinor
	}
	totalQuantity := balanceQuantityMilli + receivedQuantityMilli
	if totalQuantity <= 0 {
		return receivedUnitCostMinor
	}
	totalValue := balanceQuantityMilli*balanceAverageCostMinor + receivedQuantityMilli*receivedUnitCostMinor
	return totalValue / totalQuantity
}

type CatalogItem struct {
	ProductID      string `json:"product_id"`
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	CategoryID     string `json:"category_id,omitempty"`
	PriceMinor     int64  `json:"price_minor"`
	TrackStock     bool   `json:"track_stock"`
	AvailableMilli int64  `json:"available_milli"`
}

type Shift struct {
	ID                string     `json:"id"`
	WebsiteID         string     `json:"website_id"`
	UserID            string     `json:"user_id"`
	UserName          string     `json:"user_name"`
	Status            string     `json:"status"`
	OpeningCashMinor  int64      `json:"opening_cash_minor"`
	CashSalesMinor    int64      `json:"cash_sales_minor"`
	NonCashSalesMinor int64      `json:"non_cash_sales_minor"`
	CashRefundsMinor  int64      `json:"cash_refunds_minor"`
	CashInMinor       int64      `json:"cash_in_minor"`
	CashOutMinor      int64      `json:"cash_out_minor"`
	ExpectedCashMinor int64      `json:"expected_cash_minor"`
	CountedCashMinor  *int64     `json:"counted_cash_minor,omitempty"`
	VarianceMinor     *int64     `json:"variance_minor,omitempty"`
	Note              string     `json:"note"`
	OpenedAt          time.Time  `json:"opened_at"`
	ClosedAt          *time.Time `json:"closed_at,omitempty"`
}

type SaleItem struct {
	ID                    string `json:"id"`
	ProductID             string `json:"product_id"`
	ProductName           string `json:"product_name"`
	SKU                   string `json:"sku"`
	QuantityMilli         int64  `json:"quantity_milli"`
	ReturnedQuantityMilli int64  `json:"returned_quantity_milli"`
	UnitPriceMinor        int64  `json:"unit_price_minor"`
	UnitCostMinor         int64  `json:"unit_cost_minor"`
	LineTotalMinor        int64  `json:"line_total_minor"`
}

type SalePayment struct {
	ID              string `json:"id"`
	PaymentMethodID string `json:"payment_method_id,omitempty"`
	Kind            string `json:"kind"`
	AmountMinor     int64  `json:"amount_minor"`
	TenderedMinor   int64  `json:"tendered_minor"`
	ChangeMinor     int64  `json:"change_minor"`
	Reference       string `json:"reference,omitempty"`
}

type Sale struct {
	ID                 string        `json:"id"`
	WebsiteID          string        `json:"website_id"`
	ShiftID            string        `json:"shift_id,omitempty"`
	CashierID          string        `json:"cashier_id"`
	CustomerName       string        `json:"customer_name,omitempty"`
	CashierName        string        `json:"cashier_name"`
	Number             string        `json:"number"`
	Status             string        `json:"status"`
	IdempotencyKey     string        `json:"-"`
	SubtotalMinor      int64         `json:"subtotal_minor"`
	DiscountMinor      int64         `json:"discount_minor"`
	TaxMinor           int64         `json:"tax_minor"`
	ServiceChargeMinor int64         `json:"service_charge_minor"`
	RoundingMinor      int64         `json:"rounding_minor"`
	TotalMinor         int64         `json:"total_minor"`
	COGSMinor          int64         `json:"cogs_minor"`
	BrandName          string        `json:"brand_name"`
	ReceiptHeader      string        `json:"receipt_header"`
	ReceiptFooter      string        `json:"receipt_footer"`
	VoidReason         string        `json:"void_reason,omitempty"`
	Items              []SaleItem    `json:"items,omitempty"`
	Payments           []SalePayment `json:"payments,omitempty"`
	Replayed           bool          `json:"replayed,omitempty"`
	CreatedAt          time.Time     `json:"created_at"`
}

type CheckoutItem struct {
	ProductID     string `json:"product_id"`
	QuantityMilli int64  `json:"quantity_milli"`
}

type CheckoutPayment struct {
	PaymentMethodID string `json:"payment_method_id"`
	AmountMinor     int64  `json:"amount_minor"`
	TenderedMinor   int64  `json:"tendered_minor"`
	Reference       string `json:"reference"`
}

type ReturnItem struct {
	SaleItemID    string `json:"sale_item_id"`
	QuantityMilli int64  `json:"quantity_milli"`
}

type SaleReturn struct {
	ID          string `json:"id"`
	SaleID      string `json:"sale_id"`
	RefundKind  string `json:"refund_kind"`
	RefundMinor int64  `json:"refund_minor"`
	Reason      string `json:"reason"`
	Sale        Sale   `json:"sale"`
}

type SalesSummary struct {
	SalesCount       int              `json:"sales_count"`
	TotalMinor       int64            `json:"total_minor"`
	DiscountMinor    int64            `json:"discount_minor"`
	TaxMinor         int64            `json:"tax_minor"`
	COGSMinor        int64            `json:"cogs_minor"`
	GrossProfitMinor int64            `json:"gross_profit_minor"`
	ByKind           map[string]int64 `json:"by_kind"`
	OpenShifts       int              `json:"open_shifts"`
}

// BasisPointsAmount returns amount * bps / 10000, rounded half up.
func BasisPointsAmount(amountMinor int64, bps int) int64 {
	if amountMinor <= 0 || bps <= 0 {
		return 0
	}
	return (amountMinor*int64(bps) + 5000) / 10000
}

// RoundToNearest rounds a total to the nearest multiple, returning the
// rounded total and the signed rounding difference.
func RoundToNearest(totalMinor, multipleMinor int64) (int64, int64) {
	if multipleMinor <= 1 {
		return totalMinor, 0
	}
	rounded := ((totalMinor + multipleMinor/2) / multipleMinor) * multipleMinor
	return rounded, rounded - totalMinor
}

type RecipeItem struct {
	ID              string `json:"id"`
	RawMaterialID   string `json:"raw_material_id"`
	RawMaterialName string `json:"raw_material_name"`
	QuantityMilli   int64  `json:"quantity_milli"`
	UnitCostMinor   int64  `json:"unit_cost_minor"`
	LineCostMinor   int64  `json:"line_cost_minor"`
}

type Recipe struct {
	ID                  string       `json:"id"`
	WebsiteID           string       `json:"website_id"`
	ProductID           string       `json:"product_id"`
	ProductName         string       `json:"product_name"`
	Version             int          `json:"version"`
	Status              string       `json:"status"`
	YieldMilli          int64        `json:"yield_milli"`
	AdditionalCostMinor int64        `json:"additional_cost_minor"`
	DeductOnSale        bool         `json:"deduct_on_sale"`
	Note                string       `json:"note"`
	Items               []RecipeItem `json:"items,omitempty"`
	BatchCostMinor      int64        `json:"batch_cost_minor"`
	UnitCostMinor       int64        `json:"unit_cost_minor"`
	PriceMinor          int64        `json:"price_minor"`
	MarginMinor         int64        `json:"margin_minor"`
	CreatedAt           time.Time    `json:"created_at"`
}

type Production struct {
	ID                  string    `json:"id"`
	WebsiteID           string    `json:"website_id"`
	RecipeID            string    `json:"recipe_id"`
	ProductID           string    `json:"product_id"`
	ProductName         string    `json:"product_name"`
	BatchesMilli        int64     `json:"batches_milli"`
	PlannedYieldMilli   int64     `json:"planned_yield_milli"`
	ActualYieldMilli    int64     `json:"actual_yield_milli"`
	WasteMilli          int64     `json:"waste_milli"`
	IngredientCostMinor int64     `json:"ingredient_cost_minor"`
	AdditionalCostMinor int64     `json:"additional_cost_minor"`
	WasteCostMinor      int64     `json:"waste_cost_minor"`
	UnitCostMinor       int64     `json:"unit_cost_minor"`
	Note                string    `json:"note"`
	IdempotencyKey      string    `json:"-"`
	Replayed            bool      `json:"replayed,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type WasteRecord struct {
	ID            string    `json:"id"`
	WebsiteID     string    `json:"website_id"`
	ItemType      string    `json:"item_type"`
	ItemID        string    `json:"item_id"`
	ItemName      string    `json:"item_name"`
	QuantityMilli int64     `json:"quantity_milli"`
	ValueMinor    int64     `json:"value_minor"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}

type OpnameItem struct {
	ID                   string `json:"id"`
	ItemType             string `json:"item_type"`
	ItemID               string `json:"item_id"`
	ItemName             string `json:"item_name"`
	SystemQuantityMilli  int64  `json:"system_quantity_milli"`
	CountedQuantityMilli *int64 `json:"counted_quantity_milli,omitempty"`
	VarianceMilli        *int64 `json:"variance_milli,omitempty"`
	UnitCostMinor        int64  `json:"unit_cost_minor"`
	VarianceValueMinor   int64  `json:"variance_value_minor"`
}

type OpnameSession struct {
	ID                 string       `json:"id"`
	WebsiteID          string       `json:"website_id"`
	Status             string       `json:"status"`
	Note               string       `json:"note"`
	CreatedBy          string       `json:"created_by"`
	ApprovedBy         string       `json:"approved_by,omitempty"`
	Items              []OpnameItem `json:"items,omitempty"`
	VarianceValueMinor int64        `json:"variance_value_minor"`
	CreatedAt          time.Time    `json:"created_at"`
}

type Expense struct {
	ID          string    `json:"id"`
	WebsiteID   string    `json:"website_id"`
	Category    string    `json:"category"`
	AccountCode string    `json:"account_code"`
	AmountMinor int64     `json:"amount_minor"`
	Note        string    `json:"note"`
	ExpenseDate string    `json:"expense_date"`
	CreatedAt   time.Time `json:"created_at"`
}

type Receivable struct {
	ID             string    `json:"id"`
	WebsiteID      string    `json:"website_id"`
	SaleID         string    `json:"sale_id,omitempty"`
	CustomerName   string    `json:"customer_name"`
	AmountMinor    int64     `json:"amount_minor"`
	PaidMinor      int64     `json:"paid_minor"`
	RemainingMinor int64     `json:"remaining_minor"`
	DueDate        string    `json:"due_date,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type Payable struct {
	PurchaseID     string    `json:"purchase_id"`
	Number         string    `json:"number"`
	SupplierName   string    `json:"supplier_name"`
	AmountMinor    int64     `json:"amount_minor"`
	PaidMinor      int64     `json:"paid_minor"`
	RemainingMinor int64     `json:"remaining_minor"`
	ExpectedDate   string    `json:"expected_date,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type AccountBalance struct {
	AccountCode  string `json:"account_code"`
	AccountName  string `json:"account_name"`
	DebitMinor   int64  `json:"debit_minor"`
	CreditMinor  int64  `json:"credit_minor"`
	BalanceMinor int64  `json:"balance_minor"`
}

type PeriodClose struct {
	ID         string     `json:"id"`
	WebsiteID  string     `json:"website_id"`
	Period     string     `json:"period"`
	ClosedAt   time.Time  `json:"closed_at"`
	ReopenedAt *time.Time `json:"reopened_at,omitempty"`
	Closed     bool       `json:"closed"`
}

type Device struct {
	ID             string     `json:"id"`
	WebsiteID      string     `json:"website_id"`
	UserID         string     `json:"user_id,omitempty"`
	Name           string     `json:"name"`
	Platform       string     `json:"platform"`
	ClientDeviceID string     `json:"client_device_id"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	LastSeenAt     time.Time  `json:"last_seen_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type SyncOperation struct {
	ID                string          `json:"id"`
	WebsiteID         string          `json:"website_id"`
	DeviceID          string          `json:"device_id,omitempty"`
	UserID            string          `json:"user_id,omitempty"`
	ClientOperationID string          `json:"client_operation_id"`
	Type              string          `json:"type"`
	Payload           json.RawMessage `json:"payload,omitempty"`
	Status            string          `json:"status"`
	Reason            string          `json:"reason,omitempty"`
	ResultID          string          `json:"result_id,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type AuditLog struct {
	ID         string    `json:"id"`
	WebsiteID  string    `json:"website_id"`
	UserID     string    `json:"user_id,omitempty"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	CreatedAt  time.Time `json:"created_at"`
}
