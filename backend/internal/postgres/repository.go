package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(ctx context.Context, databaseURL string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Repository{pool: pool, queries: db.New(pool)}, nil
}

func (r *Repository) Close() {
	r.pool.Close()
}

func (r *Repository) Queries() *db.Queries {
	return r.queries
}

func parseUUID(value string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(value); err != nil {
		return pgtype.UUID{}, repository.ErrNotFound
	}
	return id, nil
}

func optionalUUID(value string) (pgtype.UUID, error) {
	if value == "" {
		return pgtype.UUID{}, nil
	}
	return parseUUID(value)
}

func uuidString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return repository.ErrConflict
	}
	return err
}

func authUser(user db.User) domain.AuthUser {
	return domain.AuthUser{
		User:         domain.User{ID: uuidString(user.ID), Name: user.Name, Email: user.Email, Phone: user.Phone, Locale: user.Locale},
		PasswordHash: user.PasswordHash,
		Active:       user.Active,
	}
}

func session(value db.AuthSession) domain.Session {
	out := domain.Session{
		ID:               uuidString(value.ID),
		UserID:           uuidString(value.UserID),
		RefreshTokenHash: value.RefreshTokenHash,
		UserAgent:        value.UserAgent,
		ExpiresAt:        value.ExpiresAt.Time,
		CreatedAt:        value.CreatedAt.Time,
	}
	if value.PreviousRefreshTokenHash.Valid {
		out.PreviousRefreshTokenHash = value.PreviousRefreshTokenHash.String
	}
	if value.RevokedAt.Valid {
		revokedAt := value.RevokedAt.Time
		out.RevokedAt = &revokedAt
	}
	return out
}

func (r *Repository) UserByEmail(ctx context.Context, email string) (domain.AuthUser, error) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.AuthUser{}, mapErr(err)
	}
	return authUser(user), nil
}

func (r *Repository) UserByID(ctx context.Context, id string) (domain.AuthUser, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return domain.AuthUser{}, err
	}
	user, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		return domain.AuthUser{}, mapErr(err)
	}
	return authUser(user), nil
}

func (r *Repository) Membership(ctx context.Context, websiteID, userID string) (domain.Membership, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Membership{}, err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Membership{}, err
	}
	membership, err := r.queries.GetMembership(ctx, db.GetMembershipParams{WebsiteID: websiteUUID, UserID: userUUID})
	if err != nil {
		return domain.Membership{}, mapErr(err)
	}
	website, err := r.queries.GetWebsite(ctx, websiteUUID)
	if err != nil {
		return domain.Membership{}, mapErr(err)
	}
	return domain.Membership{
		WebsiteID:     uuidString(membership.WebsiteID),
		UserID:        uuidString(membership.UserID),
		Role:          domain.Role(membership.Role),
		WebsiteActive: website.Active,
	}, nil
}

func (r *Repository) WebsitesForUser(ctx context.Context, userID string) ([]domain.Website, error) {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListWebsitesForUser(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Website, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Website{
			ID: uuidString(row.ID), Name: row.Name, Slug: row.Slug,
			Currency: row.Currency, Timezone: row.Timezone, Locale: row.Locale, Active: row.Active,
		})
	}
	return out, nil
}

func (r *Repository) Brand(ctx context.Context, websiteID string) (domain.Brand, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Brand{}, err
	}
	brand, err := r.queries.GetBrandConfig(ctx, websiteUUID)
	if err != nil {
		return domain.Brand{}, mapErr(err)
	}
	return domain.Brand{
		WebsiteID: uuidString(brand.WebsiteID), Name: brand.Name, Initials: brand.Initials,
		Tagline: brand.Tagline, AccentColor: brand.AccentColor, Address: brand.Address,
		Phone: brand.Phone, Email: brand.Email, ReceiptHeader: brand.ReceiptHeader,
		ReceiptFooter: brand.ReceiptFooter,
	}, nil
}

func (r *Repository) CreateSession(ctx context.Context, userID, refreshTokenHash, userAgent string, expiresAt time.Time) (domain.Session, error) {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Session{}, err
	}
	created, err := r.queries.CreateAuthSession(ctx, db.CreateAuthSessionParams{
		UserID: userUUID, RefreshTokenHash: refreshTokenHash, UserAgent: userAgent,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return domain.Session{}, err
	}
	return session(created), nil
}

func (r *Repository) SessionByID(ctx context.Context, id string) (domain.Session, error) {
	sessionID, err := parseUUID(id)
	if err != nil {
		return domain.Session{}, err
	}
	found, err := r.queries.GetAuthSessionByID(ctx, sessionID)
	if err != nil {
		return domain.Session{}, mapErr(err)
	}
	return session(found), nil
}

func (r *Repository) SessionByRefreshHash(ctx context.Context, hash string) (domain.Session, error) {
	found, err := r.queries.GetAuthSessionByRefreshHash(ctx, hash)
	if err != nil {
		return domain.Session{}, mapErr(err)
	}
	return session(found), nil
}

func (r *Repository) SessionByPreviousRefreshHash(ctx context.Context, hash string) (domain.Session, error) {
	found, err := r.queries.GetAuthSessionByPreviousRefreshHash(ctx, pgtype.Text{String: hash, Valid: hash != ""})
	if err != nil {
		return domain.Session{}, mapErr(err)
	}
	return session(found), nil
}

func (r *Repository) RotateSession(ctx context.Context, sessionID, newRefreshTokenHash string, expiresAt time.Time) (domain.Session, error) {
	id, err := parseUUID(sessionID)
	if err != nil {
		return domain.Session{}, err
	}
	rotated, err := r.queries.RotateAuthSession(ctx, db.RotateAuthSessionParams{
		ID: id, RefreshTokenHash: newRefreshTokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return domain.Session{}, mapErr(err)
	}
	return session(rotated), nil
}

func (r *Repository) RevokeSession(ctx context.Context, sessionID, userID string) error {
	id, err := parseUUID(sessionID)
	if err != nil {
		return err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	rows, err := r.queries.RevokeAuthSession(ctx, db.RevokeAuthSessionParams{ID: id, UserID: userUUID})
	if err != nil {
		return err
	}
	if rows == 0 {
		if _, err := r.SessionByID(ctx, sessionID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) RevokeSessionByRefreshHash(ctx context.Context, hash string) error {
	rows, err := r.queries.RevokeAuthSessionByRefreshHash(ctx, hash)
	if err != nil {
		return err
	}
	if rows == 0 {
		if _, err := r.SessionByRefreshHash(ctx, hash); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) SessionsForUser(ctx context.Context, userID string) ([]domain.Session, error) {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListAuthSessionsForUser(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(rows))
	for _, row := range rows {
		out = append(out, session(row))
	}
	return out, nil
}

func (r *Repository) Categories(ctx context.Context, websiteID string, limit, offset int) ([]domain.Category, int, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListCategories(ctx, db.ListCategoriesParams{WebsiteID: id, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountCategories(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Category, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Category{ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID), Name: row.Name})
	}
	return out, int(total), nil
}

func (r *Repository) AddCategory(ctx context.Context, websiteID, name string) (domain.Category, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return domain.Category{}, err
	}
	row, err := r.queries.CreateCategory(ctx, db.CreateCategoryParams{WebsiteID: id, Name: name})
	if err != nil {
		return domain.Category{}, mapErr(err)
	}
	return domain.Category{ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID), Name: row.Name}, nil
}

func (r *Repository) Units(ctx context.Context, websiteID string, limit, offset int) ([]domain.Unit, int, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListUnits(ctx, db.ListUnitsParams{WebsiteID: id, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountUnits(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Unit, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Unit{ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID), Name: row.Name, Symbol: row.Symbol})
	}
	return out, int(total), nil
}

func (r *Repository) AddUnit(ctx context.Context, websiteID, name, symbol string) (domain.Unit, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return domain.Unit{}, err
	}
	row, err := r.queries.CreateUnit(ctx, db.CreateUnitParams{WebsiteID: id, Name: name, Symbol: symbol})
	if err != nil {
		return domain.Unit{}, mapErr(err)
	}
	return domain.Unit{ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID), Name: row.Name, Symbol: row.Symbol}, nil
}

func (r *Repository) Suppliers(ctx context.Context, websiteID string, limit, offset int) ([]domain.Supplier, int, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListSuppliers(ctx, db.ListSuppliersParams{WebsiteID: id, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountSuppliers(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Supplier, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Supplier{ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID), Name: row.Name, Phone: row.Phone, Email: row.Email})
	}
	return out, int(total), nil
}

func (r *Repository) AddSupplier(ctx context.Context, websiteID, name, phone, email string) (domain.Supplier, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return domain.Supplier{}, err
	}
	row, err := r.queries.CreateSupplier(ctx, db.CreateSupplierParams{WebsiteID: id, Name: name, Phone: phone, Email: email})
	if err != nil {
		return domain.Supplier{}, err
	}
	return domain.Supplier{ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID), Name: row.Name, Phone: row.Phone, Email: row.Email}, nil
}

func product(row db.Product) domain.Product {
	return domain.Product{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		CategoryID: uuidString(row.CategoryID), UnitID: uuidString(row.UnitID),
		SKU: row.Sku, Name: row.Name, Kind: row.Kind,
		PriceMinor: row.PriceMinor, CostMinor: row.CostMinor,
		TrackStock: row.TrackStock, Active: row.Active,
	}
}

func (r *Repository) Products(ctx context.Context, websiteID string, limit, offset int) ([]domain.Product, int, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListProducts(ctx, db.ListProductsParams{WebsiteID: id, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountProducts(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Product, 0, len(rows))
	for _, row := range rows {
		out = append(out, product(row))
	}
	return out, int(total), nil
}

func (r *Repository) AddProduct(ctx context.Context, value domain.Product) (domain.Product, error) {
	websiteID, err := parseUUID(value.WebsiteID)
	if err != nil {
		return domain.Product{}, err
	}
	categoryID, err := optionalUUID(value.CategoryID)
	if err != nil {
		return domain.Product{}, err
	}
	unitID, err := optionalUUID(value.UnitID)
	if err != nil {
		return domain.Product{}, err
	}
	row, err := r.queries.CreateProduct(ctx, db.CreateProductParams{
		WebsiteID: websiteID, CategoryID: categoryID, UnitID: unitID,
		Sku: value.SKU, Name: value.Name, Kind: value.Kind,
		PriceMinor: value.PriceMinor, CostMinor: value.CostMinor, TrackStock: value.TrackStock,
	})
	if err != nil {
		return domain.Product{}, mapErr(err)
	}
	return product(row), nil
}

func rawMaterial(row db.RawMaterial) domain.RawMaterial {
	return domain.RawMaterial{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		UnitID: uuidString(row.UnitID), SKU: row.Sku, Name: row.Name,
		CostMinor: row.CostMinor, Active: row.Active,
	}
}

func (r *Repository) RawMaterials(ctx context.Context, websiteID string, limit, offset int) ([]domain.RawMaterial, int, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListRawMaterials(ctx, db.ListRawMaterialsParams{WebsiteID: id, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountRawMaterials(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.RawMaterial, 0, len(rows))
	for _, row := range rows {
		out = append(out, rawMaterial(row))
	}
	return out, int(total), nil
}

func (r *Repository) AddRawMaterial(ctx context.Context, value domain.RawMaterial) (domain.RawMaterial, error) {
	websiteID, err := parseUUID(value.WebsiteID)
	if err != nil {
		return domain.RawMaterial{}, err
	}
	unitID, err := optionalUUID(value.UnitID)
	if err != nil {
		return domain.RawMaterial{}, err
	}
	row, err := r.queries.CreateRawMaterial(ctx, db.CreateRawMaterialParams{
		WebsiteID: websiteID, UnitID: unitID, Sku: value.SKU, Name: value.Name, CostMinor: value.CostMinor,
	})
	if err != nil {
		return domain.RawMaterial{}, mapErr(err)
	}
	return rawMaterial(row), nil
}

func (r *Repository) Audit(ctx context.Context, websiteID, userID, action, entityType, entityID string) error {
	websiteUUID, _ := optionalUUID(websiteID)
	userUUID, _ := optionalUUID(userID)
	return r.queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
		WebsiteID: websiteUUID, UserID: userUUID, Action: action,
		EntityType: entityType, EntityID: entityID, Detail: []byte("{}"),
	})
}

func website(row db.Website) domain.Website {
	return domain.Website{
		ID: uuidString(row.ID), Name: row.Name, Slug: row.Slug,
		Currency: row.Currency, Timezone: row.Timezone, Locale: row.Locale, Active: row.Active,
	}
}

func (r *Repository) SetWebsiteActive(ctx context.Context, websiteID string, active bool) (domain.Website, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return domain.Website{}, err
	}
	row, err := r.queries.SetWebsiteActive(ctx, db.SetWebsiteActiveParams{ID: id, Active: active})
	if err != nil {
		return domain.Website{}, mapErr(err)
	}
	return website(row), nil
}

func (r *Repository) AuditLogs(ctx context.Context, websiteID string, limit, offset int) ([]domain.AuditLog, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListAuditLogs(ctx, db.ListAuditLogsParams{
		WebsiteID: id, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.AuditLog, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.AuditLog{
			ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
			UserID: uuidString(row.UserID), Action: row.Action,
			EntityType: row.EntityType, EntityID: row.EntityID,
			CreatedAt: row.CreatedAt.Time,
		})
	}
	return out, nil
}

func (r *Repository) WebsiteByID(ctx context.Context, websiteID string) (domain.Website, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return domain.Website{}, err
	}
	row, err := r.queries.GetWebsite(ctx, id)
	if err != nil {
		return domain.Website{}, mapErr(err)
	}
	return website(row), nil
}

func (r *Repository) CreateWebsiteForUser(ctx context.Context, userID string, value domain.Website, brand domain.Brand) (domain.Website, error) {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.Website{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Website{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	created, err := queries.CreateNewWebsite(ctx, db.CreateNewWebsiteParams{
		Name: value.Name, Slug: value.Slug, Currency: value.Currency,
		Timezone: value.Timezone, Locale: value.Locale,
	})
	if err != nil {
		return domain.Website{}, mapErr(err)
	}
	if _, err := queries.UpsertBrandConfig(ctx, db.UpsertBrandConfigParams{
		WebsiteID: created.ID, Name: brand.Name, Initials: brand.Initials,
		Tagline: brand.Tagline, AccentColor: brand.AccentColor, Address: brand.Address,
		Phone: brand.Phone, Email: brand.Email, ReceiptHeader: brand.ReceiptHeader,
		ReceiptFooter: brand.ReceiptFooter,
	}); err != nil {
		return domain.Website{}, mapErr(err)
	}
	defaults := domain.DefaultWebsiteSettings(uuidString(created.ID))
	if _, err := queries.UpsertWebsiteSettings(ctx, settingsParams(created.ID, defaults)); err != nil {
		return domain.Website{}, err
	}
	if _, err := queries.UpsertPaymentMethod(ctx, db.UpsertPaymentMethodParams{
		WebsiteID: created.ID, Name: "Cash", Kind: "cash",
	}); err != nil {
		return domain.Website{}, err
	}
	if err := queries.UpsertMembership(ctx, db.UpsertMembershipParams{
		WebsiteID: created.ID, UserID: userUUID, Role: string(domain.RoleOwner),
	}); err != nil {
		return domain.Website{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Website{}, mapErr(err)
	}
	return website(created), nil
}

func (r *Repository) UpdateWebsite(ctx context.Context, value domain.Website) (domain.Website, error) {
	id, err := parseUUID(value.ID)
	if err != nil {
		return domain.Website{}, err
	}
	row, err := r.queries.UpdateWebsite(ctx, db.UpdateWebsiteParams{
		ID: id, Name: value.Name, Currency: value.Currency,
		Timezone: value.Timezone, Locale: value.Locale,
	})
	if err != nil {
		return domain.Website{}, mapErr(err)
	}
	return website(row), nil
}

func (r *Repository) UpdateBrand(ctx context.Context, brand domain.Brand) (domain.Brand, error) {
	websiteID, err := parseUUID(brand.WebsiteID)
	if err != nil {
		return domain.Brand{}, err
	}
	row, err := r.queries.UpsertBrandConfig(ctx, db.UpsertBrandConfigParams{
		WebsiteID: websiteID, Name: brand.Name, Initials: brand.Initials,
		Tagline: brand.Tagline, AccentColor: brand.AccentColor, Address: brand.Address,
		Phone: brand.Phone, Email: brand.Email, ReceiptHeader: brand.ReceiptHeader,
		ReceiptFooter: brand.ReceiptFooter,
	})
	if err != nil {
		return domain.Brand{}, mapErr(err)
	}
	return domain.Brand{
		WebsiteID: uuidString(row.WebsiteID), Name: row.Name, Initials: row.Initials,
		Tagline: row.Tagline, AccentColor: row.AccentColor, Address: row.Address,
		Phone: row.Phone, Email: row.Email, ReceiptHeader: row.ReceiptHeader,
		ReceiptFooter: row.ReceiptFooter,
	}, nil
}

func settings(row db.WebsiteSetting) domain.WebsiteSettings {
	return domain.WebsiteSettings{
		WebsiteID: uuidString(row.WebsiteID), TaxEnabled: row.TaxEnabled,
		TaxRateBps: int(row.TaxRateBps), ServiceChargeEnabled: row.ServiceChargeEnabled,
		ServiceChargeBps: int(row.ServiceChargeBps), RoundingMinor: row.RoundingMinor,
		AllowNegativeStock: row.AllowNegativeStock, LowStockThreshold: int(row.LowStockThreshold),
		RequireShift: row.RequireShift, TransactionNumberFormat: row.TransactionNumberFormat,
		ReceiptCopies: int(row.ReceiptCopies),
	}
}

func settingsParams(websiteID pgtype.UUID, value domain.WebsiteSettings) db.UpsertWebsiteSettingsParams {
	return db.UpsertWebsiteSettingsParams{
		WebsiteID: websiteID, TaxEnabled: value.TaxEnabled, TaxRateBps: int32(value.TaxRateBps),
		ServiceChargeEnabled: value.ServiceChargeEnabled, ServiceChargeBps: int32(value.ServiceChargeBps),
		RoundingMinor: value.RoundingMinor, AllowNegativeStock: value.AllowNegativeStock,
		LowStockThreshold: int32(value.LowStockThreshold), RequireShift: value.RequireShift,
		TransactionNumberFormat: value.TransactionNumberFormat, ReceiptCopies: int32(value.ReceiptCopies),
	}
}

func (r *Repository) Settings(ctx context.Context, websiteID string) (domain.WebsiteSettings, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return domain.WebsiteSettings{}, err
	}
	row, err := r.queries.GetWebsiteSettings(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultWebsiteSettings(websiteID), nil
	}
	if err != nil {
		return domain.WebsiteSettings{}, err
	}
	return settings(row), nil
}

func (r *Repository) UpdateSettings(ctx context.Context, value domain.WebsiteSettings) (domain.WebsiteSettings, error) {
	id, err := parseUUID(value.WebsiteID)
	if err != nil {
		return domain.WebsiteSettings{}, err
	}
	row, err := r.queries.UpsertWebsiteSettings(ctx, settingsParams(id, value))
	if err != nil {
		return domain.WebsiteSettings{}, mapErr(err)
	}
	return settings(row), nil
}

func (r *Repository) WebsiteUsers(ctx context.Context, websiteID string) ([]domain.WebsiteUser, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListWebsiteUsers(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]domain.WebsiteUser, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.WebsiteUser{
			User: domain.User{
				ID: uuidString(row.ID), Name: row.Name, Email: row.Email,
				Phone: row.Phone, Locale: row.Locale,
			},
			Role: domain.Role(row.Role), Active: row.Active,
		})
	}
	return out, nil
}

func (r *Repository) CountWebsiteOwners(ctx context.Context, websiteID string) (int, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return 0, err
	}
	count, err := r.queries.CountWebsiteOwners(ctx, id)
	return int(count), err
}

func (r *Repository) AddWebsiteUser(ctx context.Context, websiteID, name, email, phone, locale, passwordHash string, role domain.Role) (domain.WebsiteUser, bool, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.WebsiteUser{}, false, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.WebsiteUser{}, false, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	created := false
	user, err := queries.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		user, err = queries.CreateManagedUser(ctx, db.CreateManagedUserParams{
			Name: name, Email: email, Phone: phone, Locale: locale, PasswordHash: passwordHash,
		})
		created = err == nil
	}
	if err != nil {
		return domain.WebsiteUser{}, false, mapErr(err)
	}
	if _, err := queries.GetMembership(ctx, db.GetMembershipParams{WebsiteID: websiteUUID, UserID: user.ID}); err == nil {
		return domain.WebsiteUser{}, created, repository.ErrConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.WebsiteUser{}, created, err
	}
	if err := queries.UpsertMembership(ctx, db.UpsertMembershipParams{
		WebsiteID: websiteUUID, UserID: user.ID, Role: string(role),
	}); err != nil {
		return domain.WebsiteUser{}, created, mapErr(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.WebsiteUser{}, created, mapErr(err)
	}
	return domain.WebsiteUser{User: authUser(user).User, Role: role, Active: user.Active}, created, nil
}

func (r *Repository) UpdateMembershipRole(ctx context.Context, websiteID, userID string, role domain.Role) error {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	rows, err := r.queries.UpdateMembershipRole(ctx, db.UpdateMembershipRoleParams{
		WebsiteID: websiteUUID, UserID: userUUID, Role: string(role),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *Repository) RemoveMembership(ctx context.Context, websiteID, userID string) error {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return err
	}
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	rows, err := r.queries.DeleteMembership(ctx, db.DeleteMembershipParams{WebsiteID: websiteUUID, UserID: userUUID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *Repository) SetUserActive(ctx context.Context, userID string, active bool) error {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	rows, err := r.queries.UpdateUserActive(ctx, db.UpdateUserActiveParams{ID: userUUID, Active: active})
	if err != nil {
		return err
	}
	if rows == 0 {
		return repository.ErrNotFound
	}
	if !active {
		_, err = r.queries.RevokeUserSessions(ctx, userUUID)
	}
	return err
}

func (r *Repository) UpdateProfile(ctx context.Context, userID, name, phone, locale string) (domain.AuthUser, error) {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return domain.AuthUser{}, err
	}
	user, err := r.queries.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		ID: userUUID, Name: name, Phone: phone, Locale: locale,
	})
	if err != nil {
		return domain.AuthUser{}, mapErr(err)
	}
	return authUser(user), nil
}

func (r *Repository) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	rows, err := r.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{ID: userUUID, PasswordHash: passwordHash})
	if err != nil {
		return err
	}
	if rows == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *Repository) RevokeUserSessionsExcept(ctx context.Context, userID, sessionID string) error {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	sessionUUID, err := parseUUID(sessionID)
	if err != nil {
		return err
	}
	_, err = r.queries.RevokeUserSessionsExcept(ctx, db.RevokeUserSessionsExceptParams{UserID: userUUID, ID: sessionUUID})
	return err
}

func (r *Repository) RevokeUserSessions(ctx context.Context, userID string) error {
	userUUID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	_, err = r.queries.RevokeUserSessions(ctx, userUUID)
	return err
}

func paymentMethod(row db.PaymentMethod) domain.PaymentMethod {
	return domain.PaymentMethod{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		Name: row.Name, Kind: row.Kind, Active: row.Active,
	}
}

func (r *Repository) PaymentMethods(ctx context.Context, websiteID string) ([]domain.PaymentMethod, error) {
	id, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListPaymentMethods(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PaymentMethod, 0, len(rows))
	for _, row := range rows {
		out = append(out, paymentMethod(row))
	}
	return out, nil
}

func (r *Repository) AddPaymentMethod(ctx context.Context, method domain.PaymentMethod) (domain.PaymentMethod, error) {
	websiteID, err := parseUUID(method.WebsiteID)
	if err != nil {
		return domain.PaymentMethod{}, err
	}
	row, err := r.queries.CreatePaymentMethod(ctx, db.CreatePaymentMethodParams{
		WebsiteID: websiteID, Name: method.Name, Kind: method.Kind, Active: method.Active,
	})
	if err != nil {
		return domain.PaymentMethod{}, mapErr(err)
	}
	return paymentMethod(row), nil
}

func (r *Repository) UpdatePaymentMethod(ctx context.Context, method domain.PaymentMethod) (domain.PaymentMethod, error) {
	id, err := parseUUID(method.ID)
	if err != nil {
		return domain.PaymentMethod{}, err
	}
	websiteID, err := parseUUID(method.WebsiteID)
	if err != nil {
		return domain.PaymentMethod{}, err
	}
	row, err := r.queries.UpdatePaymentMethod(ctx, db.UpdatePaymentMethodParams{
		ID: id, WebsiteID: websiteID, Name: method.Name, Kind: method.Kind, Active: method.Active,
	})
	if err != nil {
		return domain.PaymentMethod{}, mapErr(err)
	}
	return paymentMethod(row), nil
}
