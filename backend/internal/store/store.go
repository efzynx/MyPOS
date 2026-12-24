package store

import (
	"fmt"
	"sort"
	"sync"

	"github.com/efzynx/MyPOS/backend/internal/domain"
)

// Store is the in-memory foundation store. It keeps the tenant and role
// rules testable before the PostgreSQL repository replaces it behind the
// same shapes. Seed data is dummy template data, not client data.
type Store struct {
	mu           sync.RWMutex
	websites     map[string]domain.Website
	brands       map[string]domain.Brand
	users        map[string]domain.User
	usersByEmail map[string]string
	memberships  []domain.Membership
	categories   map[string]domain.Category
	units        map[string]domain.Unit
	suppliers    map[string]domain.Supplier
	products     map[string]domain.Product
	rawMaterials map[string]domain.RawMaterial
	sequence     int
}

func NewSeeded() *Store {
	s := &Store{
		websites:     map[string]domain.Website{},
		brands:       map[string]domain.Brand{},
		users:        map[string]domain.User{},
		usersByEmail: map[string]string{},
		categories:   map[string]domain.Category{},
		units:        map[string]domain.Unit{},
		suppliers:    map[string]domain.Supplier{},
		products:     map[string]domain.Product{},
		rawMaterials: map[string]domain.RawMaterial{},
	}
	s.websites["web_demo"] = domain.Website{ID: "web_demo", Name: "Demo Store", Slug: "demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "en"}
	s.websites["web_other"] = domain.Website{ID: "web_other", Name: "Other Demo Store", Slug: "other-demo", Currency: "IDR", Timezone: "Asia/Jakarta", Locale: "id"}
	s.brands["web_demo"] = domain.Brand{WebsiteID: "web_demo", Name: "MyPOS", Initials: "MP", Tagline: "Dummy template store", AccentColor: "#087f5b", ReceiptHeader: "MYPOS", ReceiptFooter: "Thank you"}
	s.brands["web_other"] = domain.Brand{WebsiteID: "web_other", Name: "MyPOS Blue", Initials: "MP", Tagline: "Dummy template store", AccentColor: "#175cd3", ReceiptHeader: "MyPOS Blue", ReceiptFooter: "Thank you"}
	for _, user := range []domain.User{
		{ID: "usr_owner", Name: "Demo Owner", Email: "owner@demo.mypos.local"},
		{ID: "usr_warehouse", Name: "Demo Warehouse Admin", Email: "warehouse@demo.mypos.local"},
		{ID: "usr_cashier", Name: "Demo Cashier", Email: "cashier@demo.mypos.local"},
		{ID: "usr_other_owner", Name: "Other Demo Owner", Email: "other@demo.mypos.local"},
	} {
		s.users[user.ID] = user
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

func (s *Store) UserByEmail(email string) (domain.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.usersByEmail[email]
	if !ok {
		return domain.User{}, false
	}
	user, ok := s.users[id]
	return user, ok
}

func (s *Store) UserByID(id string) (domain.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	return user, ok
}

func (s *Store) Membership(websiteID, userID string) (domain.Membership, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.memberships {
		if m.WebsiteID == websiteID && m.UserID == userID {
			return m, true
		}
	}
	return domain.Membership{}, false
}

func (s *Store) WebsitesForUser(userID string) []domain.Website {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Website
	for _, m := range s.memberships {
		if m.UserID == userID {
			out = append(out, s.websites[m.WebsiteID])
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) Brand(websiteID string) (domain.Brand, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	brand, ok := s.brands[websiteID]
	return brand, ok
}

func (s *Store) Categories(websiteID string) []domain.Category {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Category
	for _, v := range s.categories {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) AddCategory(websiteID, name string) domain.Category {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := domain.Category{ID: s.nextID("cat"), WebsiteID: websiteID, Name: name}
	s.categories[v.ID] = v
	return v
}

func (s *Store) Units(websiteID string) []domain.Unit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Unit
	for _, v := range s.units {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) AddUnit(websiteID, name, symbol string) domain.Unit {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := domain.Unit{ID: s.nextID("unit"), WebsiteID: websiteID, Name: name, Symbol: symbol}
	s.units[v.ID] = v
	return v
}

func (s *Store) Suppliers(websiteID string) []domain.Supplier {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Supplier
	for _, v := range s.suppliers {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) AddSupplier(websiteID, name, phone, email string) domain.Supplier {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := domain.Supplier{ID: s.nextID("sup"), WebsiteID: websiteID, Name: name, Phone: phone, Email: email}
	s.suppliers[v.ID] = v
	return v
}

func (s *Store) Products(websiteID string) []domain.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Product
	for _, v := range s.products {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) AddProduct(v domain.Product) domain.Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.ID = s.nextID("prd")
	v.Active = true
	s.products[v.ID] = v
	return v
}

func (s *Store) RawMaterials(websiteID string) []domain.RawMaterial {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.RawMaterial
	for _, v := range s.rawMaterials {
		if v.WebsiteID == websiteID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) AddRawMaterial(v domain.RawMaterial) domain.RawMaterial {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.ID = s.nextID("raw")
	v.Active = true
	s.rawMaterials[v.ID] = v
	return v
}
