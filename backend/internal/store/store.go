package store

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// Store is the in-memory dummy store used only when DATABASE_URL is not
// set. It implements the same repository contract as PostgreSQL so tenant,
// role, and session rules stay testable. Seed data is dummy template data.
type Store struct {
	mu               sync.RWMutex
	websites         map[string]domain.Website
	brands           map[string]domain.Brand
	users            map[string]domain.AuthUser
	usersByEmail     map[string]string
	memberships      []domain.Membership
	sessions         map[string]domain.Session
	categories       map[string]domain.Category
	units            map[string]domain.Unit
	suppliers        map[string]domain.Supplier
	products         map[string]domain.Product
	rawMaterials     map[string]domain.RawMaterial
	settings         map[string]domain.WebsiteSettings
	payments         map[string]domain.PaymentMethod
	balances         map[string]domain.StockBalance
	movements        []domain.StockMovement
	batches          []domain.StockBatch
	purchases        map[string]domain.Purchase
	receipts         map[string]domain.PurchaseReceipt
	purchasePayments []domain.PurchasePayment
	journals         []domain.JournalEntry
	shifts           map[string]domain.Shift
	shiftMovements   []shiftMovement
	sales            map[string]domain.Sale
	saleReturns      []saleReturnRecord
	sequences        map[string]int64
	recipes          map[string]domain.Recipe
	productions      map[string]domain.Production
	wasteRecords     []domain.WasteRecord
	opnameSessions   map[string]domain.OpnameSession
	expenses         []domain.Expense
	receivables      []domain.Receivable
	periodCloses     []domain.PeriodClose
	devices          []domain.Device
	syncOperations   []domain.SyncOperation
	auditLogs        []domain.AuditLog
	sequence         int
}

func NewSeeded(dummyPassword string) *Store {
	passwordHash := ""
	if dummyPassword != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(dummyPassword), bcrypt.DefaultCost)
		if err == nil {
			passwordHash = string(hash)
		}
	}
	s := &Store{
		websites:     map[string]domain.Website{},
		brands:       map[string]domain.Brand{},
		users:        map[string]domain.AuthUser{},
		usersByEmail: map[string]string{},
		sessions:     map[string]domain.Session{},
		categories:   map[string]domain.Category{},
		units:        map[string]domain.Unit{},
		suppliers:    map[string]domain.Supplier{},
		products:     map[string]domain.Product{},
		rawMaterials: map[string]domain.RawMaterial{},
		settings:     map[string]domain.WebsiteSettings{},
		payments:     map[string]domain.PaymentMethod{},
	}
	s.websites["web_demo"] = domain.Website{ID: "web_demo", Name: "Demo Store", Slug: "demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "en", Active: true}
	s.websites["web_other"] = domain.Website{ID: "web_other", Name: "Other Demo Store", Slug: "other-demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "id", Active: true}
	s.brands["web_demo"] = domain.Brand{WebsiteID: "web_demo", Name: "MyPOS", Initials: "MP", Tagline: "Dummy template store", AccentColor: "#087f5b", ReceiptHeader: "MYPOS", ReceiptFooter: "Thank you"}
	s.brands["web_other"] = domain.Brand{WebsiteID: "web_other", Name: "MyPOS Blue", Initials: "MP", Tagline: "Dummy template store", AccentColor: "#175cd3", ReceiptHeader: "MYPOS BLUE", ReceiptFooter: "Thank you"}
	for _, user := range []domain.User{
		{ID: "usr_owner", Name: "Demo Owner", Email: "owner@demo.mypos.local", Locale: "en"},
		{ID: "usr_warehouse", Name: "Demo Warehouse Admin", Email: "warehouse@demo.mypos.local", Locale: "en"},
		{ID: "usr_cashier", Name: "Demo Cashier", Email: "cashier@demo.mypos.local", Locale: "en"},
		{ID: "usr_other_owner", Name: "Other Demo Owner", Email: "other@demo.mypos.local", Locale: "id"},
	} {
		s.users[user.ID] = domain.AuthUser{User: user, PasswordHash: passwordHash, Active: true}
		s.usersByEmail[user.Email] = user.ID
	}
	s.memberships = []domain.Membership{
		{WebsiteID: "web_demo", UserID: "usr_owner", Role: domain.RoleOwner},
		{WebsiteID: "web_demo", UserID: "usr_warehouse", Role: domain.RoleWarehouseAdmin},
		{WebsiteID: "web_demo", UserID: "usr_cashier", Role: domain.RoleCashier},
		{WebsiteID: "web_other", UserID: "usr_other_owner", Role: domain.RoleOwner},
	}
	s.categories["cat_general"] = domain.Category{ID: "cat_general", WebsiteID: "web_demo", Name: "General"}
	s.units["unit_piece"] = domain.Unit{ID: "unit_piece", WebsiteID: "web_demo", Name: "Piece", Symbol: "pc"}
	s.suppliers["sup_demo"] = domain.Supplier{ID: "sup_demo", WebsiteID: "web_demo", Name: "Demo Supplier"}
	s.products["prd_demo"] = domain.Product{ID: "prd_demo", WebsiteID: "web_demo", CategoryID: "cat_general", UnitID: "unit_piece", SKU: "DEMO-001", Name: "Dummy Product", Kind: "finished", PriceMinor: 1000000, CostMinor: 600000, TrackStock: true, Active: true}
	s.settings["web_demo"] = domain.DefaultWebsiteSettings("web_demo")
	s.settings["web_other"] = domain.DefaultWebsiteSettings("web_other")
	s.payments["pay_cash_demo"] = domain.PaymentMethod{ID: "pay_cash_demo", WebsiteID: "web_demo", Name: "Cash", Kind: "cash", Active: true}
	s.payments["pay_cash_other"] = domain.PaymentMethod{ID: "pay_cash_other", WebsiteID: "web_other", Name: "Cash", Kind: "cash", Active: true}
	s.rawMaterials["raw_demo"] = domain.RawMaterial{ID: "raw_demo", WebsiteID: "web_demo", UnitID: "unit_piece", SKU: "RAW-001", Name: "Dummy Raw Material", CostMinor: 100000, Active: true}
	return s
}

func (s *Store) nextID(prefix string) string {
	s.sequence++
	return fmt.Sprintf("%s_%d", prefix, s.sequence)
}

func page[T any](items []T, limit, offset int) ([]T, int) {
	total := len(items)
	if offset > total {
		return []T{}, total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return items[offset:end], total
}

func (s *Store) UserByEmail(_ context.Context, email string) (domain.AuthUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.usersByEmail[email]
	if !ok {
		return domain.AuthUser{}, repository.ErrNotFound
	}
	return s.users[id], nil
}

func (s *Store) UserByID(_ context.Context, id string) (domain.AuthUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	if !ok {
		return domain.AuthUser{}, repository.ErrNotFound
	}
	return user, nil
}

func (s *Store) Membership(_ context.Context, websiteID, userID string) (domain.Membership, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.memberships {
		if m.WebsiteID == websiteID && m.UserID == userID {
			m.WebsiteActive = s.websites[websiteID].Active
			return m, nil
		}
	}
	return domain.Membership{}, repository.ErrNotFound
}

func (s *Store) WebsitesForUser(_ context.Context, userID string) ([]domain.Website, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Website{}
	for _, m := range s.memberships {
		if m.UserID == userID {
			out = append(out, s.websites[m.WebsiteID])
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *Store) Brand(_ context.Context, websiteID string) (domain.Brand, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	brand, ok := s.brands[websiteID]
	if !ok {
		return domain.Brand{}, repository.ErrNotFound
	}
	return brand, nil
}

func (s *Store) CreateSession(_ context.Context, userID, refreshTokenHash, userAgent string, expiresAt time.Time) (domain.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := domain.Session{
		ID: s.nextID("ses"), UserID: userID, RefreshTokenHash: refreshTokenHash,
		UserAgent: userAgent, ExpiresAt: expiresAt, CreatedAt: time.Now().UTC(),
	}
	s.sessions[session.ID] = session
	return session, nil
}

func (s *Store) SessionByID(_ context.Context, id string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	if !ok {
		return domain.Session{}, repository.ErrNotFound
	}
	return session, nil
}

func (s *Store) SessionByRefreshHash(_ context.Context, hash string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, session := range s.sessions {
		if session.RefreshTokenHash == hash {
			return session, nil
		}
	}
	return domain.Session{}, repository.ErrNotFound
}

func (s *Store) SessionByPreviousRefreshHash(_ context.Context, hash string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, session := range s.sessions {
		if hash != "" && session.PreviousRefreshTokenHash == hash {
			return session, nil
		}
	}
	return domain.Session{}, repository.ErrNotFound
}

func (s *Store) RotateSession(_ context.Context, sessionID, newRefreshTokenHash string, expiresAt time.Time) (domain.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok || session.RevokedAt != nil {
		return domain.Session{}, repository.ErrNotFound
	}
	session.PreviousRefreshTokenHash = session.RefreshTokenHash
	session.RefreshTokenHash = newRefreshTokenHash
	session.ExpiresAt = expiresAt
	s.sessions[sessionID] = session
	return session, nil
}

func (s *Store) RevokeSession(_ context.Context, sessionID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok || session.UserID != userID {
		return repository.ErrNotFound
	}
	if session.RevokedAt == nil {
		now := time.Now().UTC()
		session.RevokedAt = &now
		s.sessions[sessionID] = session
	}
	return nil
}

func (s *Store) RevokeSessionByRefreshHash(_ context.Context, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, session := range s.sessions {
		if session.RefreshTokenHash == hash && session.RevokedAt == nil {
			now := time.Now().UTC()
			session.RevokedAt = &now
			s.sessions[id] = session
			return nil
		}
	}
	return repository.ErrNotFound
}

func (s *Store) SessionsForUser(_ context.Context, userID string) ([]domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Session{}
	now := time.Now().UTC()
	for _, session := range s.sessions {
		if session.UserID == userID && session.ActiveAt(now) {
			out = append(out, session)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) Categories(_ context.Context, websiteID string, limit, offset int) ([]domain.Category, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Category{}
	for _, v := range s.categories {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) AddCategory(_ context.Context, websiteID, name string) (domain.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := domain.Category{ID: s.nextID("cat"), WebsiteID: websiteID, Name: name}
	s.categories[v.ID] = v
	return v, nil
}

func (s *Store) Units(_ context.Context, websiteID string, limit, offset int) ([]domain.Unit, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Unit{}
	for _, v := range s.units {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) AddUnit(_ context.Context, websiteID, name, symbol string) (domain.Unit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := domain.Unit{ID: s.nextID("unit"), WebsiteID: websiteID, Name: name, Symbol: symbol}
	s.units[v.ID] = v
	return v, nil
}

func (s *Store) Suppliers(_ context.Context, websiteID string, limit, offset int) ([]domain.Supplier, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Supplier{}
	for _, v := range s.suppliers {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) AddSupplier(_ context.Context, websiteID, name, phone, email string) (domain.Supplier, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := domain.Supplier{ID: s.nextID("sup"), WebsiteID: websiteID, Name: name, Phone: phone, Email: email}
	s.suppliers[v.ID] = v
	return v, nil
}

func (s *Store) Products(_ context.Context, websiteID string, limit, offset int) ([]domain.Product, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Product{}
	for _, v := range s.products {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) AddProduct(_ context.Context, v domain.Product) (domain.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.ID = s.nextID("prd")
	v.Active = true
	s.products[v.ID] = v
	return v, nil
}

func (s *Store) RawMaterials(_ context.Context, websiteID string, limit, offset int) ([]domain.RawMaterial, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.RawMaterial{}
	for _, v := range s.rawMaterials {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	items, total := page(out, limit, offset)
	return items, total, nil
}

func (s *Store) AddRawMaterial(_ context.Context, v domain.RawMaterial) (domain.RawMaterial, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.ID = s.nextID("raw")
	v.Active = true
	s.rawMaterials[v.ID] = v
	return v, nil
}

func (s *Store) Audit(_ context.Context, websiteID, userID, action, entityType, entityID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID: s.nextID("aud"), WebsiteID: websiteID, UserID: userID,
		Action: action, EntityType: entityType, EntityID: entityID,
		CreatedAt: time.Now().UTC(),
	})
	return nil
}

func (s *Store) SetWebsiteActive(_ context.Context, websiteID string, active bool) (domain.Website, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	website, ok := s.websites[websiteID]
	if !ok {
		return domain.Website{}, repository.ErrNotFound
	}
	website.Active = active
	s.websites[websiteID] = website
	return website, nil
}

func (s *Store) AuditLogs(_ context.Context, websiteID string, limit, offset int) ([]domain.AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.AuditLog{}
	for _, entry := range s.auditLogs {
		if entry.WebsiteID == websiteID {
			out = append(out, entry)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}

func (s *Store) WebsiteByID(_ context.Context, websiteID string) (domain.Website, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	website, ok := s.websites[websiteID]
	if !ok {
		return domain.Website{}, repository.ErrNotFound
	}
	return website, nil
}

func (s *Store) CreateWebsiteForUser(_ context.Context, userID string, website domain.Website, brand domain.Brand) (domain.Website, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.websites {
		if existing.Slug == website.Slug {
			return domain.Website{}, repository.ErrConflict
		}
	}
	website.ID = s.nextID("web")
	website.Active = true
	brand.WebsiteID = website.ID
	s.websites[website.ID] = website
	s.brands[website.ID] = brand
	s.settings[website.ID] = domain.DefaultWebsiteSettings(website.ID)
	payment := domain.PaymentMethod{ID: s.nextID("pay"), WebsiteID: website.ID, Name: "Cash", Kind: "cash", Active: true}
	s.payments[payment.ID] = payment
	s.memberships = append(s.memberships, domain.Membership{WebsiteID: website.ID, UserID: userID, Role: domain.RoleOwner})
	return website, nil
}

func (s *Store) UpdateWebsite(_ context.Context, website domain.Website) (domain.Website, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.websites[website.ID]
	if !ok {
		return domain.Website{}, repository.ErrNotFound
	}
	website.Slug = existing.Slug
	s.websites[website.ID] = website
	return website, nil
}

func (s *Store) UpdateBrand(_ context.Context, brand domain.Brand) (domain.Brand, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.websites[brand.WebsiteID]; !ok {
		return domain.Brand{}, repository.ErrNotFound
	}
	s.brands[brand.WebsiteID] = brand
	return brand, nil
}

func (s *Store) Settings(_ context.Context, websiteID string) (domain.WebsiteSettings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	settings, ok := s.settings[websiteID]
	if !ok {
		if _, exists := s.websites[websiteID]; !exists {
			return domain.WebsiteSettings{}, repository.ErrNotFound
		}
		return domain.DefaultWebsiteSettings(websiteID), nil
	}
	return settings, nil
}

func (s *Store) UpdateSettings(_ context.Context, settings domain.WebsiteSettings) (domain.WebsiteSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.websites[settings.WebsiteID]; !ok {
		return domain.WebsiteSettings{}, repository.ErrNotFound
	}
	s.settings[settings.WebsiteID] = settings
	return settings, nil
}

func (s *Store) WebsiteUsers(_ context.Context, websiteID string) ([]domain.WebsiteUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.WebsiteUser{}
	for _, m := range s.memberships {
		if m.WebsiteID != websiteID {
			continue
		}
		user := s.users[m.UserID]
		out = append(out, domain.WebsiteUser{User: user.User, Role: m.Role, Active: user.Active})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *Store) CountWebsiteOwners(_ context.Context, websiteID string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, m := range s.memberships {
		if m.WebsiteID == websiteID && m.Role == domain.RoleOwner && s.users[m.UserID].Active {
			count++
		}
	}
	return count, nil
}

func (s *Store) AddWebsiteUser(_ context.Context, websiteID, name, email, phone, locale, passwordHash string, role domain.Role) (domain.WebsiteUser, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.websites[websiteID]; !ok {
		return domain.WebsiteUser{}, false, repository.ErrNotFound
	}
	created := false
	userID, exists := s.usersByEmail[email]
	if !exists {
		userID = s.nextID("usr")
		s.users[userID] = domain.AuthUser{
			User:         domain.User{ID: userID, Name: name, Email: email, Phone: phone, Locale: locale},
			PasswordHash: passwordHash, Active: true,
		}
		s.usersByEmail[email] = userID
		created = true
	}
	for _, m := range s.memberships {
		if m.WebsiteID == websiteID && m.UserID == userID {
			return domain.WebsiteUser{}, created, repository.ErrConflict
		}
	}
	s.memberships = append(s.memberships, domain.Membership{WebsiteID: websiteID, UserID: userID, Role: role})
	user := s.users[userID]
	return domain.WebsiteUser{User: user.User, Role: role, Active: user.Active}, created, nil
}

func (s *Store) UpdateMembershipRole(_ context.Context, websiteID, userID string, role domain.Role) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, m := range s.memberships {
		if m.WebsiteID == websiteID && m.UserID == userID {
			s.memberships[i].Role = role
			return nil
		}
	}
	return repository.ErrNotFound
}

func (s *Store) RemoveMembership(_ context.Context, websiteID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, m := range s.memberships {
		if m.WebsiteID == websiteID && m.UserID == userID {
			s.memberships = append(s.memberships[:i], s.memberships[i+1:]...)
			return nil
		}
	}
	return repository.ErrNotFound
}

func (s *Store) SetUserActive(_ context.Context, userID string, active bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[userID]
	if !ok {
		return repository.ErrNotFound
	}
	user.Active = active
	s.users[userID] = user
	if !active {
		now := time.Now().UTC()
		for id, session := range s.sessions {
			if session.UserID == userID && session.RevokedAt == nil {
				session.RevokedAt = &now
				s.sessions[id] = session
			}
		}
	}
	return nil
}

func (s *Store) UpdateProfile(_ context.Context, userID, name, phone, locale string) (domain.AuthUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[userID]
	if !ok {
		return domain.AuthUser{}, repository.ErrNotFound
	}
	user.Name = name
	user.Phone = phone
	user.Locale = locale
	s.users[userID] = user
	return user, nil
}

func (s *Store) UpdatePassword(_ context.Context, userID, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[userID]
	if !ok {
		return repository.ErrNotFound
	}
	user.PasswordHash = passwordHash
	s.users[userID] = user
	return nil
}

func (s *Store) RevokeUserSessionsExcept(_ context.Context, userID, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for id, session := range s.sessions {
		if session.UserID == userID && id != sessionID && session.RevokedAt == nil {
			session.RevokedAt = &now
			s.sessions[id] = session
		}
	}
	return nil
}

func (s *Store) RevokeUserSessions(_ context.Context, userID string) error {
	return s.RevokeUserSessionsExcept(context.Background(), userID, "")
}

func (s *Store) PaymentMethods(_ context.Context, websiteID string) ([]domain.PaymentMethod, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.PaymentMethod{}
	for _, method := range s.payments {
		if method.WebsiteID == websiteID {
			out = append(out, method)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *Store) AddPaymentMethod(_ context.Context, method domain.PaymentMethod) (domain.PaymentMethod, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.payments {
		if existing.WebsiteID == method.WebsiteID && existing.Name == method.Name {
			return domain.PaymentMethod{}, repository.ErrConflict
		}
	}
	method.ID = s.nextID("pay")
	s.payments[method.ID] = method
	return method, nil
}

func (s *Store) UpdatePaymentMethod(_ context.Context, method domain.PaymentMethod) (domain.PaymentMethod, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.payments[method.ID]
	if !ok || existing.WebsiteID != method.WebsiteID {
		return domain.PaymentMethod{}, repository.ErrNotFound
	}
	for _, other := range s.payments {
		if other.ID != method.ID && other.WebsiteID == method.WebsiteID && other.Name == method.Name {
			return domain.PaymentMethod{}, repository.ErrConflict
		}
	}
	s.payments[method.ID] = method
	return method, nil
}

type shiftMovement struct {
	shiftID      string
	movementType string
	amountMinor  int64
	reason       string
}

type saleReturnRecord struct {
	shiftID     string
	refundKind  string
	refundMinor int64
}
