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

var ErrShiftRequired = errors.New("an open shift is required")

var ErrShiftAlreadyOpen = errors.New("shift already open")

var ErrPaymentMismatch = errors.New("payments do not cover the sale total")

var ErrInactiveProduct = errors.New("product is inactive")

var ErrVarianceNoteRequired = errors.New("a note is required when cash variance is not zero")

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

	Catalog(ctx context.Context, websiteID string) ([]domain.CatalogItem, error)
	OpenShift(ctx context.Context, websiteID, userID string, openingCashMinor int64) (domain.Shift, error)
	CurrentShift(ctx context.Context, websiteID, userID string) (domain.Shift, error)
	Shifts(ctx context.Context, websiteID string, limit, offset int) ([]domain.Shift, error)
	ShiftCashMovement(ctx context.Context, websiteID, shiftID, userID, movementType string, amountMinor int64, reason string) (domain.Shift, error)
	CloseShift(ctx context.Context, websiteID, shiftID, userID string, countedCashMinor int64, note string) (domain.Shift, error)
	Checkout(ctx context.Context, websiteID, userID, idempotencyKey, customerName, dueDate string, items []domain.CheckoutItem, payments []domain.CheckoutPayment, discountMinor int64) (domain.Sale, error)
	Sales(ctx context.Context, websiteID string, limit, offset int) ([]domain.Sale, int, error)
	SaleByID(ctx context.Context, websiteID, saleID string) (domain.Sale, error)
	VoidSale(ctx context.Context, websiteID, saleID, userID, reason string) (domain.Sale, error)
	ReturnSale(ctx context.Context, websiteID, saleID, userID, refundKind, reason string, items []domain.ReturnItem) (domain.SaleReturn, error)
	SalesSummary(ctx context.Context, websiteID string) (domain.SalesSummary, error)

	CreateRecipe(ctx context.Context, websiteID, userID string, recipe domain.Recipe, activate bool) (domain.Recipe, error)
	Recipes(ctx context.Context, websiteID string, limit, offset int) ([]domain.Recipe, error)
	RecipeByID(ctx context.Context, websiteID, recipeID string) (domain.Recipe, error)
	ActivateRecipe(ctx context.Context, websiteID, recipeID string) (domain.Recipe, error)
	RunProduction(ctx context.Context, websiteID, userID, recipeID, idempotencyKey string, batchesMilli, actualYieldMilli, wasteMilli int64, note string) (domain.Production, error)
	Productions(ctx context.Context, websiteID string, limit, offset int) ([]domain.Production, error)
	RecordWaste(ctx context.Context, websiteID, userID, itemType, itemID string, quantityMilli int64, reason string) (domain.WasteRecord, error)
	WasteRecords(ctx context.Context, websiteID string, limit, offset int) ([]domain.WasteRecord, error)
	CreateOpname(ctx context.Context, websiteID, userID, note string) (domain.OpnameSession, error)
	OpnameSessions(ctx context.Context, websiteID string, limit, offset int) ([]domain.OpnameSession, error)
	OpnameByID(ctx context.Context, websiteID, sessionID string) (domain.OpnameSession, error)
	CountOpname(ctx context.Context, websiteID, sessionID string, counts map[string]int64) (domain.OpnameSession, error)
	TransitionOpname(ctx context.Context, websiteID, sessionID, userID, action string) (domain.OpnameSession, error)

	CreateManualJournal(ctx context.Context, websiteID, userID, memo string, lines []domain.JournalLine) (domain.JournalEntry, error)
	RecordExpense(ctx context.Context, websiteID, userID, category string, amountMinor int64, note, expenseDate string) (domain.Expense, error)
	Expenses(ctx context.Context, websiteID string, limit, offset int) ([]domain.Expense, error)
	Receivables(ctx context.Context, websiteID string, limit, offset int) ([]domain.Receivable, error)
	PayReceivable(ctx context.Context, websiteID, userID, receivableID string, amountMinor int64, note string) (domain.Receivable, error)
	Payables(ctx context.Context, websiteID string) ([]domain.Payable, error)
	ClosePeriod(ctx context.Context, websiteID, userID, period string) (domain.PeriodClose, error)
	ReopenPeriod(ctx context.Context, websiteID, period string) (domain.PeriodClose, error)
	PeriodCloses(ctx context.Context, websiteID string) ([]domain.PeriodClose, error)
	AllJournals(ctx context.Context, websiteID string) ([]domain.JournalEntry, error)
	AllSales(ctx context.Context, websiteID string) ([]domain.Sale, error)

	RegisterDevice(ctx context.Context, websiteID, userID, name, platform, clientDeviceID string) (domain.Device, error)
	Devices(ctx context.Context, websiteID string) ([]domain.Device, error)
	DeviceByID(ctx context.Context, websiteID, deviceID string) (domain.Device, error)
	RevokeDevice(ctx context.Context, websiteID, deviceID string) (domain.Device, error)
	TouchDevice(ctx context.Context, deviceID string) error
	SyncOperationByClientID(ctx context.Context, websiteID, clientOperationID string) (domain.SyncOperation, error)
	SyncOperationByID(ctx context.Context, websiteID, operationID string) (domain.SyncOperation, error)
	SaveSyncOperation(ctx context.Context, operation domain.SyncOperation) (domain.SyncOperation, error)
	UpdateSyncOperation(ctx context.Context, operationID, status, reason, resultID string) (domain.SyncOperation, error)
	SyncOperations(ctx context.Context, websiteID string, limit, offset int) ([]domain.SyncOperation, error)

	SetWebsiteActive(ctx context.Context, websiteID string, active bool) (domain.Website, error)
	AuditLogs(ctx context.Context, websiteID string, limit, offset int) ([]domain.AuditLog, error)

	Audit(ctx context.Context, websiteID, userID, action, entityType, entityID string) error
}
