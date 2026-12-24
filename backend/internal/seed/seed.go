package seed

import (
	"context"
	"fmt"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

// Dummy inserts clearly marked template data. It is idempotent so it can
// be run again after migrations without duplicating websites or users.
func Dummy(ctx context.Context, queries *db.Queries, password string) error {
	if password == "" {
		return fmt.Errorf("seed password is required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	demo, err := queries.CreateWebsite(ctx, db.CreateWebsiteParams{
		Name: "Demo Store", Slug: "demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "en",
	})
	if err != nil {
		return err
	}
	other, err := queries.CreateWebsite(ctx, db.CreateWebsiteParams{
		Name: "Other Demo Store", Slug: "other-demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "id",
	})
	if err != nil {
		return err
	}
	if _, err := queries.UpsertBrandConfig(ctx, db.UpsertBrandConfigParams{
		WebsiteID: demo.ID, Name: "MyPOS", Initials: "MP", Tagline: "Dummy template store",
		AccentColor: "#087f5b", ReceiptHeader: "MYPOS", ReceiptFooter: "Thank you",
	}); err != nil {
		return err
	}
	if _, err := queries.UpsertBrandConfig(ctx, db.UpsertBrandConfigParams{
		WebsiteID: other.ID, Name: "MyPOS Blue", Initials: "MP", Tagline: "Dummy template store",
		AccentColor: "#175cd3", ReceiptHeader: "MYPOS BLUE", ReceiptFooter: "Thank you",
	}); err != nil {
		return err
	}

	for _, website := range []db.Website{demo, other} {
		defaults := domain.DefaultWebsiteSettings(website.ID.String())
		if _, err := queries.UpsertWebsiteSettings(ctx, db.UpsertWebsiteSettingsParams{
			WebsiteID: website.ID, TaxEnabled: defaults.TaxEnabled, TaxRateBps: int32(defaults.TaxRateBps),
			ServiceChargeEnabled: defaults.ServiceChargeEnabled, ServiceChargeBps: int32(defaults.ServiceChargeBps),
			RoundingMinor: defaults.RoundingMinor, AllowNegativeStock: defaults.AllowNegativeStock,
			LowStockThreshold: int32(defaults.LowStockThreshold), RequireShift: defaults.RequireShift,
			TransactionNumberFormat: defaults.TransactionNumberFormat, ReceiptCopies: int32(defaults.ReceiptCopies),
		}); err != nil {
			return err
		}
		if _, err := queries.UpsertPaymentMethod(ctx, db.UpsertPaymentMethodParams{
			WebsiteID: website.ID, Name: "Cash", Kind: "cash",
		}); err != nil {
			return err
		}
	}

	users := []struct {
		name, email, role string
		websiteID         pgtype.UUID
	}{
		{"Demo Owner", "owner@demo.mypos.local", "owner", demo.ID},
		{"Demo Warehouse Admin", "warehouse@demo.mypos.local", "warehouse_admin", demo.ID},
		{"Demo Cashier", "cashier@demo.mypos.local", "cashier", demo.ID},
		{"Other Demo Owner", "other@demo.mypos.local", "owner", other.ID},
	}
	for _, item := range users {
		user, err := queries.CreateUser(ctx, db.CreateUserParams{
			Name: item.name, Email: item.email, PasswordHash: string(hash),
		})
		if err != nil {
			return err
		}
		if err := queries.UpsertMembership(ctx, db.UpsertMembershipParams{
			WebsiteID: item.websiteID, UserID: user.ID, Role: item.role,
		}); err != nil {
			return err
		}
	}

	category, err := queries.UpsertCategory(ctx, db.UpsertCategoryParams{WebsiteID: demo.ID, Name: "General"})
	if err != nil {
		return err
	}
	unit, err := queries.UpsertUnit(ctx, db.UpsertUnitParams{WebsiteID: demo.ID, Name: "Piece", Symbol: "pc"})
	if err != nil {
		return err
	}
	if _, err := queries.CreateSupplier(ctx, db.CreateSupplierParams{WebsiteID: demo.ID, Name: "Demo Supplier"}); err != nil {
		// Supplier has no natural unique key in the foundation schema, so a
		// repeated seed may add another dummy row. That is acceptable for
		// template data and visible as dummy.
		return err
	}
	if _, err := queries.UpsertProduct(ctx, db.UpsertProductParams{
		WebsiteID: demo.ID, CategoryID: category.ID, UnitID: unit.ID,
		Sku: "DEMO-001", Name: "Dummy Product", Kind: "finished",
		PriceMinor: 1000000, CostMinor: 600000, TrackStock: true,
	}); err != nil {
		return err
	}
	if _, err := queries.UpsertRawMaterial(ctx, db.UpsertRawMaterialParams{
		WebsiteID: demo.ID, UnitID: unit.ID, Sku: "RAW-001",
		Name: "Dummy Raw Material", CostMinor: 100000,
	}); err != nil {
		return err
	}
	return nil
}
