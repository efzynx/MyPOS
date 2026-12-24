package repository

import (
	"context"
	"errors"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
)

var ErrNotFound = errors.New("not found")

var ErrConflict = errors.New("conflict")

var ErrInsufficientStock = errors.New("insufficient stock")

var ErrOverReceive = errors.New("received quantity exceeds ordered quantity")

var ErrOverpay = errors.New("payment exceeds outstanding payable")

type Repository interface {
	UserByEmail(ctx context.Context, email string) (domain.AuthUser, error)
	UserByID(ctx context.Context, id string) (domain.AuthUser, error)
	Membership(ctx context.Context, websiteID, userID string) (domain.Membership, error)
	WebsitesForUser(ctx context.Context, userID string) ([]domain.Website, error)
	Brand(ctx context.Context, websiteID string) (domain.Brand, error)
	WebsiteByID(ctx context.Context, websiteID string) (domain.Website, error)
	CreateWebsiteForUser(ctx context.Context, userID string, website domain.Website, brand domain.Brand) (domain.Website, error)
	UpdateWebsite(ctx context.Context, website domain.Website) (domain.Website, error)
	UpdateBrand(ctx context.Context, brand domain.Brand) (domain.Brand, error)
	Settings(ctx context.Context, websiteID string) (domain.WebsiteSettings, error)
	UpdateSettings(ctx context.Context, settings domain.WebsiteSettings) (domain.WebsiteSettings, error)
	WebsiteUsers(ctx context.Context, websiteID string) ([]domain.WebsiteUser, error)
	CountWebsiteOwners(ctx context.Context, websiteID string) (int, error)
	AddWebsiteUser(ctx context.Context, websiteID, name, email, phone, locale, passwordHash string, role domain.Role) (domain.WebsiteUser, bool, error)
	UpdateMembershipRole(ctx context.Context, websiteID, userID string, role domain.Role) error
	RemoveMembership(ctx context.Context, websiteID, userID string) error
	SetUserActive(ctx context.Context, userID string, active bool) error
	UpdateProfile(ctx context.Context, userID, name, phone, locale string) (domain.AuthUser, error)
	UpdatePassword(ctx context.Context, userID, passwordHash string) error
	RevokeUserSessionsExcept(ctx context.Context, userID, sessionID string) error
	RevokeUserSessions(ctx context.Context, userID string) error
	PaymentMethods(ctx context.Context, websiteID string) ([]domain.PaymentMethod, error)
	AddPaymentMethod(ctx context.Context, method domain.PaymentMethod) (domain.PaymentMethod, error)
	UpdatePaymentMethod(ctx context.Context, method domain.PaymentMethod) (domain.PaymentMethod, error)

	CreateSession(ctx context.Context, userID, refreshTokenHash, userAgent string, expiresAt time.Time) (domain.Session, error)
	SessionByID(ctx context.Context, id string) (domain.Session, error)
	SessionByRefreshHash(ctx context.Context, hash string) (domain.Session, error)
	SessionByPreviousRefreshHash(ctx context.Context, hash string) (domain.Session, error)
	RotateSession(ctx context.Context, sessionID, newRefreshTokenHash string, expiresAt time.Time) (domain.Session, error)
	RevokeSession(ctx context.Context, sessionID, userID string) error
	RevokeSessionByRefreshHash(ctx context.Context, hash string) error
	SessionsForUser(ctx context.Context, userID string) ([]domain.Session, error)

	Categories(ctx context.Context, websiteID string, limit, offset int) ([]domain.Category, int, error)
	AddCategory(ctx context.Context, websiteID, name string) (domain.Category, error)
	Units(ctx context.Context, websiteID string, limit, offset int) ([]domain.Unit, int, error)
	AddUnit(ctx context.Context, websiteID, name, symbol string) (domain.Unit, error)
	Suppliers(ctx context.Context, websiteID string, limit, offset int) ([]domain.Supplier, int, error)
	AddSupplier(ctx context.Context, websiteID, name, phone, email string) (domain.Supplier, error)
	Products(ctx context.Context, websiteID string, limit, offset int) ([]domain.Product, int, error)
	AddProduct(ctx context.Context, product domain.Product) (domain.Product, error)
	RawMaterials(ctx context.Context, websiteID string, limit, offset int) ([]domain.RawMaterial, int, error)
	AddRawMaterial(ctx context.Context, material domain.RawMaterial) (domain.RawMaterial, error)

	StockBalances(ctx context.Context, websiteID string, lowThresholdMilli int64) ([]domain.StockBalance, error)
	StockMovements(ctx context.Context, websiteID string, limit, offset int) ([]domain.StockMovement, int, error)
	AdjustStock(ctx context.Context, websiteID, userID, itemType, itemID string, deltaMilli, unitCostMinor int64, reason string, allowNegative bool) (domain.StockMovement, error)
	CreatePurchase(ctx context.Context, userID string, purchase domain.Purchase, items []domain.PurchaseItem) (domain.Purchase, error)
	Purchases(ctx context.Context, websiteID string, limit, offset int) ([]domain.Purchase, int, error)
	PurchaseByID(ctx context.Context, websiteID, purchaseID string) (domain.Purchase, error)
	ReceivePurchase(ctx context.Context, websiteID, purchaseID, userID, idempotencyKey string, items []domain.ReceiveItem) (domain.PurchaseReceipt, error)
	RecordPurchasePayment(ctx context.Context, websiteID, purchaseID, userID, paymentMethodID string, amountMinor int64, note string) (domain.PurchasePayment, domain.Purchase, error)
	PurchasePayments(ctx context.Context, websiteID, purchaseID string) ([]domain.PurchasePayment, error)
	InventorySummary(ctx context.Context, websiteID string, lowThresholdMilli int64) (domain.InventorySummary, error)
	JournalEntries(ctx context.Context, websiteID string, limit, offset int) ([]domain.JournalEntry, error)

	Audit(ctx context.Context, websiteID, userID, action, entityType, entityID string) error
}
