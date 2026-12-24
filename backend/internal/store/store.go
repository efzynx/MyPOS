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
	mu           sync.RWMutex
	websites     map[string]domain.Website
	brands       map[string]domain.Brand
	users        map[string]domain.AuthUser
	usersByEmail map[string]string
	memberships  []domain.Membership
	sessions     map[string]domain.Session
	categories   map[string]domain.Category
	units        map[string]domain.Unit
	suppliers    map[string]domain.Supplier
	products     map[string]domain.Product
	rawMaterials map[string]domain.RawMaterial
	sequence     int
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
	}
	s.websites["web_demo"] = domain.Website{ID: "web_demo", Name: "Demo Store", Slug: "demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "en"}
	s.websites["web_other"] = domain.Website{ID: "web_other", Name: "Other Demo Store", Slug: "other-demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "id"}
	s.brands["web_demo"] = domain.Brand{WebsiteID: "web_demo", Name: "MyPOS", Initials: "MP", Tagline: "Dummy template store", AccentColor: "#087f5b", ReceiptHeader: "MYPOS", ReceiptFooter: "Thank you"}
	s.brands["web_other"] = domain.Brand{WebsiteID: "web_other", Name: "MyPOS Blue", Initials: "MP", Tagline: "Dummy template store", AccentColor: "#175cd3", ReceiptHeader: "MYPOS BLUE", ReceiptFooter: "Thank you"}
	for _, user := range []domain.User{
		{ID: "usr_owner", Name: "Demo Owner", Email: "owner@demo.mypos.local"},
		{ID: "usr_warehouse", Name: "Demo Warehouse Admin", Email: "warehouse@demo.mypos.local"},
		{ID: "usr_cashier", Name: "Demo Cashier", Email: "cashier@demo.mypos.local"},
		{ID: "usr_other_owner", Name: "Other Demo Owner", Email: "other@demo.mypos.local"},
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

func (s *Store) Audit(_ context.Context, _, _, _, _, _ string) error {
	return nil
}
