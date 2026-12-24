package domain

import "time"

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
