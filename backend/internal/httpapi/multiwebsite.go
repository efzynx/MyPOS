package httpapi

import (
	"net/http"
	"strings"

	"github.com/efzynx/MyPOS/backend/internal/domain"
)

// configExport is the portable template configuration of one website. It
// deliberately contains no transactions, stock, users, balances, or
// secrets, so it can seed another website without leaking operations.
type configExport struct {
	Version        int                    `json:"version"`
	Website        domain.Website         `json:"website"`
	Brand          domain.Brand           `json:"brand"`
	Settings       domain.WebsiteSettings `json:"settings"`
	PaymentMethods []domain.PaymentMethod `json:"payment_methods"`
	Categories     []domain.Category      `json:"categories"`
	Units          []domain.Unit          `json:"units"`
}

func (a *API) loadConfig(r *http.Request, websiteID string) (configExport, error) {
	website, err := a.repo.WebsiteByID(r.Context(), websiteID)
	if err != nil {
		return configExport{}, err
	}
	brand, err := a.repo.Brand(r.Context(), websiteID)
	if err != nil {
		return configExport{}, err
	}
	settings, err := a.repo.Settings(r.Context(), websiteID)
	if err != nil {
		return configExport{}, err
	}
	methods, err := a.repo.PaymentMethods(r.Context(), websiteID)
	if err != nil {
		return configExport{}, err
	}
	categories, _, err := a.repo.Categories(r.Context(), websiteID, 500, 0)
	if err != nil {
		return configExport{}, err
	}
	units, _, err := a.repo.Units(r.Context(), websiteID, 500, 0)
	if err != nil {
		return configExport{}, err
	}
	return configExport{
		Version: 1, Website: website, Brand: brand, Settings: settings,
		PaymentMethods: methods, Categories: categories, Units: units,
	}, nil
}

// applyConfig writes exported configuration into a target website: brand
// and settings are replaced, payment methods, categories, and units are
// created when missing by name. Operational data is never touched.
func (a *API) applyConfig(r *http.Request, websiteID string, config configExport) error {
	brand := config.Brand
	brand.WebsiteID = websiteID
	if _, err := a.repo.UpdateBrand(r.Context(), brand); err != nil {
		return err
	}
	settings := config.Settings
	settings.WebsiteID = websiteID
	if _, err := a.repo.UpdateSettings(r.Context(), settings); err != nil {
		return err
	}
	existingMethods, err := a.repo.PaymentMethods(r.Context(), websiteID)
	if err != nil {
		return err
	}
	methodNames := map[string]bool{}
	for _, method := range existingMethods {
		methodNames[strings.ToLower(method.Name)] = true
	}
	for _, method := range config.PaymentMethods {
		if methodNames[strings.ToLower(method.Name)] {
			continue
		}
		method.ID = ""
		method.WebsiteID = websiteID
		if _, err := a.repo.AddPaymentMethod(r.Context(), method); err != nil {
			return err
		}
	}
	existingCategories, _, err := a.repo.Categories(r.Context(), websiteID, 500, 0)
	if err != nil {
		return err
	}
	categoryNames := map[string]bool{}
	for _, category := range existingCategories {
		categoryNames[strings.ToLower(category.Name)] = true
	}
	for _, category := range config.Categories {
		if categoryNames[strings.ToLower(category.Name)] {
			continue
		}
		if _, err := a.repo.AddCategory(r.Context(), websiteID, category.Name); err != nil {
			return err
		}
	}
	existingUnits, _, err := a.repo.Units(r.Context(), websiteID, 500, 0)
	if err != nil {
		return err
	}
	unitNames := map[string]bool{}
	for _, unit := range existingUnits {
		unitNames[strings.ToLower(unit.Name)] = true
	}
	for _, unit := range config.Units {
		if unitNames[strings.ToLower(unit.Name)] {
			continue
		}
		if _, err := a.repo.AddUnit(r.Context(), websiteID, unit.Name, unit.Symbol); err != nil {
			return err
		}
	}
	return nil
}

func (a *API) exportConfig(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	config, err := a.loadConfig(r, membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, config)
}

func (a *API) importConfig(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	config, ok := decode[configExport](a, w, r)
	if !ok {
		return
	}
	if config.Version != 1 || strings.TrimSpace(config.Brand.Name) == "" ||
		!accentContrastOK(config.Brand.AccentColor) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A version 1 configuration with a valid brand is required")
		return
	}
	if err := a.applyConfig(r, membership.WebsiteID, config); err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, "config.import", "website", membership.WebsiteID)
	updated, err := a.loadConfig(r, membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// duplicateWebsite creates a new website from an existing one as a
// template. Only brand and configuration are copied, plus master data when
// explicitly requested. Transactions, stock, users, and balances never
// carry over; the requesting owner becomes the new website owner.
func (a *API) duplicateWebsite(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	req, ok := decode[struct {
		Name           string `json:"name"`
		Slug           string `json:"slug"`
		CopyMasterData bool   `json:"copy_master_data"`
	}](a, w, r)
	if !ok {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Name == "" || !slugPattern.MatchString(req.Slug) {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "A name and a valid slug are required")
		return
	}
	source, err := a.loadConfig(r, membership.WebsiteID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	website, err := a.repo.CreateWebsiteForUser(r.Context(), currentUser(r).ID, domain.Website{
		Name: req.Name, Slug: req.Slug, Currency: source.Website.Currency,
		Timezone: source.Website.Timezone, Locale: source.Website.Locale,
	}, source.Brand)
	if err != nil {
		a.writeRepoError(w, r, err, "website_not_found", "Website was not found")
		return
	}
	if err := a.applyConfig(r, website.ID, source); err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	if req.CopyMasterData {
		if err := a.copyMasterData(r, membership.WebsiteID, website.ID); err != nil {
			a.writeInternalError(w, r, err)
			return
		}
	}
	_ = a.repo.Audit(r.Context(), website.ID, currentUser(r).ID, "website.duplicate", "website", website.ID)
	brand, _ := a.repo.Brand(r.Context(), website.ID)
	writeJSON(w, http.StatusCreated, map[string]any{"website": website, "brand": brand})
}

func (a *API) copyMasterData(r *http.Request, sourceID, targetID string) error {
	// Categories and units were already copied by applyConfig; map them by
	// name so products and raw materials point at the target rows.
	sourceCategories, _, err := a.repo.Categories(r.Context(), sourceID, 500, 0)
	if err != nil {
		return err
	}
	targetCategories, _, err := a.repo.Categories(r.Context(), targetID, 500, 0)
	if err != nil {
		return err
	}
	categoryMap := map[string]string{}
	targetByName := map[string]string{}
	for _, category := range targetCategories {
		targetByName[strings.ToLower(category.Name)] = category.ID
	}
	for _, category := range sourceCategories {
		categoryMap[category.ID] = targetByName[strings.ToLower(category.Name)]
	}
	sourceUnits, _, err := a.repo.Units(r.Context(), sourceID, 500, 0)
	if err != nil {
		return err
	}
	targetUnits, _, err := a.repo.Units(r.Context(), targetID, 500, 0)
	if err != nil {
		return err
	}
	unitMap := map[string]string{}
	targetUnitByName := map[string]string{}
	for _, unit := range targetUnits {
		targetUnitByName[strings.ToLower(unit.Name)] = unit.ID
	}
	for _, unit := range sourceUnits {
		unitMap[unit.ID] = targetUnitByName[strings.ToLower(unit.Name)]
	}
	suppliers, _, err := a.repo.Suppliers(r.Context(), sourceID, 500, 0)
	if err != nil {
		return err
	}
	for _, supplier := range suppliers {
		if _, err := a.repo.AddSupplier(r.Context(), targetID, supplier.Name, supplier.Phone, supplier.Email); err != nil {
			return err
		}
	}
	products, _, err := a.repo.Products(r.Context(), sourceID, 500, 0)
	if err != nil {
		return err
	}
	for _, product := range products {
		product.ID = ""
		product.WebsiteID = targetID
		product.CategoryID = categoryMap[product.CategoryID]
		product.UnitID = unitMap[product.UnitID]
		if _, err := a.repo.AddProduct(r.Context(), product); err != nil {
			return err
		}
	}
	materials, _, err := a.repo.RawMaterials(r.Context(), sourceID, 500, 0)
	if err != nil {
		return err
	}
	for _, material := range materials {
		material.ID = ""
		material.WebsiteID = targetID
		material.UnitID = unitMap[material.UnitID]
		if _, err := a.repo.AddRawMaterial(r.Context(), material); err != nil {
			return err
		}
	}
	return nil
}

func (a *API) archiveWebsite(w http.ResponseWriter, r *http.Request) {
	a.setWebsiteActive(w, r, false)
}

func (a *API) unarchiveWebsite(w http.ResponseWriter, r *http.Request) {
	a.setWebsiteActive(w, r, true)
}

func (a *API) setWebsiteActive(w http.ResponseWriter, r *http.Request, active bool) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	website, err := a.repo.SetWebsiteActive(r.Context(), membership.WebsiteID, active)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	action := "website.archive"
	if active {
		action = "website.unarchive"
	}
	_ = a.repo.Audit(r.Context(), membership.WebsiteID, currentUser(r).ID, action, "website", membership.WebsiteID)
	writeJSON(w, http.StatusOK, website)
}

func (a *API) auditLogs(w http.ResponseWriter, r *http.Request) {
	membership, ok := a.requireOwner(w, r)
	if !ok {
		return
	}
	limit, offset := pagination(r)
	logs, err := a.repo.AuditLogs(r.Context(), membership.WebsiteID, limit, offset)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": logs})
}

// consolidatedReport sums sales and profit across only the websites the
// requesting user owns. Other tenants are never included.
func (a *API) consolidatedReport(w http.ResponseWriter, r *http.Request) {
	from, to, err := reportRange(r)
	if err != nil {
		a.writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Dates must use YYYY-MM-DD")
		return
	}
	websites, err := a.repo.WebsitesForUser(r.Context(), currentUser(r).ID)
	if err != nil {
		a.writeInternalError(w, r, err)
		return
	}
	type websiteSummary struct {
		WebsiteID       string `json:"website_id"`
		Name            string `json:"name"`
		Slug            string `json:"slug"`
		Active          bool   `json:"active"`
		Transactions    int    `json:"transactions"`
		NetRevenueMinor int64  `json:"net_revenue_minor"`
		NetProfitMinor  int64  `json:"net_profit_minor"`
	}
	summaries := []websiteSummary{}
	totalTransactions := 0
	totalRevenue := int64(0)
	totalProfit := int64(0)
	for _, website := range websites {
		membership, err := a.repo.Membership(r.Context(), website.ID, currentUser(r).ID)
		if err != nil || membership.Role != domain.RoleOwner {
			continue
		}
		sales, err := a.repo.AllSales(r.Context(), website.ID)
		if err != nil {
			a.writeInternalError(w, r, err)
			return
		}
		journals, err := a.repo.AllJournals(r.Context(), website.ID)
		if err != nil {
			a.writeInternalError(w, r, err)
			return
		}
		salesReport := domain.ComputeSalesReport(sales, journals, from, to)
		profitLoss := domain.ComputeProfitLoss(journals, from, to)
		summaries = append(summaries, websiteSummary{
			WebsiteID: website.ID, Name: website.Name, Slug: website.Slug,
			Active: website.Active, Transactions: salesReport.Transactions,
			NetRevenueMinor: salesReport.NetRevenueMinor,
			NetProfitMinor:  profitLoss.NetProfitMinor,
		})
		totalTransactions += salesReport.Transactions
		totalRevenue += salesReport.NetRevenueMinor
		totalProfit += profitLoss.NetProfitMinor
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"websites": summaries,
		"totals": map[string]any{
			"transactions":      totalTransactions,
			"net_revenue_minor": totalRevenue,
			"net_profit_minor":  totalProfit,
		},
	})
}
