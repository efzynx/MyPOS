"use client";

import { FormEvent, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { brandPresets, defaultBrand } from "@/lib/brand";
import { dictionaries, Locale } from "@/lib/i18n";
import {
  Brand,
  activateRecipe,
  CatalogItem,
  checkout,
  ConsolidatedReport,
  consolidatedReport,
  createWebsite,
  duplicateWebsite,
  exportConfig,
  importConfig,
  setWebsiteArchived,
  closeShift,
  countOpname,
  createOpname,
  createPaymentMethod,
  createRecipe,
  createPurchase,
  createWebsiteUser,
  getBrand,
  getCurrentShift,
  getInventorySummary,
  getSettings,
  InventorySummary,
  listMasterData,
  listCatalog,
  listOpname,
  listPaymentMethods,
  listProductions,
  listReceivables,
  listRecipes,
  ownerDashboard,
  OwnerDashboard,
  Payable,
  payReceivable,
  Receivable,
  recordExpense,
  registerDevice,
  resolveSyncOperation,
  revokeDevice,
  salesReportCsvUrl,
  syncBatch,
  SyncStatus,
  syncStatus,
  listPurchases,
  listSales,
  listStock,
  listWebsiteUsers,
  login,
  logout,
  openShift,
  OpnameSession,
  payPurchase,
  Production,
  Recipe,
  recordWaste,
  runProduction,
  transitionOpname,
  Purchase,
  receivePurchase,
  Sale,
  Shift,
  refreshSession,
  Session,
  PaymentMethod,
  StockBalance,
  updateBrand,
  updateSettings,
  Website,
  WebsiteSettings,
  WebsiteUser,
} from "@/lib/api";

type MasterCounts = Record<string, number>;
const resources = ["categories", "units", "suppliers", "products", "raw-materials"] as const;

export default function HomePage() {
  const [locale, setLocale] = useState<Locale>("en");
  const [presetId, setPresetId] = useState<string>(defaultBrand.id);
  const [navOpen, setNavOpen] = useState(false);
  const [view, setView] = useState("pos");
  const [restoring, setRestoring] = useState(true);
  const [email, setEmail] = useState("owner@demo.mypos.local");
  const [password, setPassword] = useState("");
  const [websites, setWebsites] = useState<Website[]>([]);
  const [counts, setCounts] = useState<MasterCounts>({});
  const [status, setStatus] = useState("");
  const [accessToken, setAccessToken] = useState("");
  const [brand, setBrand] = useState<Brand | null>(null);
  const [settings, setSettings] = useState<WebsiteSettings | null>(null);
  const [users, setUsers] = useState<WebsiteUser[]>([]);
  const [usersForbidden, setUsersForbidden] = useState(false);
  const [payments, setPayments] = useState<PaymentMethod[]>([]);
  const [newUser, setNewUser] = useState({ name: "", email: "", password: "", role: "cashier" as WebsiteUser["role"] });
  const [newPayment, setNewPayment] = useState({ name: "", kind: "cash" });
  const [summary, setSummary] = useState<InventorySummary | null>(null);
  const [stock, setStock] = useState<StockBalance[]>([]);
  const [purchases, setPurchases] = useState<Purchase[]>([]);
  const [suppliers, setSuppliers] = useState<Array<{ id: string; name: string }>>([]);
  const [catalog, setCatalog] = useState<Array<{ id: string; name: string; itemType: string }>>([]);
  const [newPurchase, setNewPurchase] = useState({ supplierId: "", itemKey: "", quantity: "1", unitCost: "0" });
  const [catalogItems, setCatalogItems] = useState<CatalogItem[]>([]);
  const [cart, setCart] = useState<Record<string, number>>({});
  const [currentShift, setCurrentShift] = useState<Shift | null>(null);
  const [sales, setSales] = useState<Sale[]>([]);
  const [lastSale, setLastSale] = useState<Sale | null>(null);
  const [posForm, setPosForm] = useState({ discount: "0", paymentMethodId: "", tendered: "0", openingCash: "0", countedCash: "0", note: "" });
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [productions, setProductions] = useState<Production[]>([]);
  const [opnameSessions, setOpnameSessions] = useState<OpnameSession[]>([]);
  const [recipeForm, setRecipeForm] = useState({ productId: "", rawMaterialId: "", yieldQuantity: "1", ingredientQuantity: "1", additionalCost: "0", deductOnSale: false });
  const [productionForm, setProductionForm] = useState({ recipeId: "", batches: "1", actualYield: "1", waste: "0" });
  const [wasteForm, setWasteForm] = useState({ itemKey: "", quantity: "1", reason: "" });
  const [opnameCounts, setOpnameCounts] = useState<Record<string, string>>({});
  const [dashboard, setDashboard] = useState<OwnerDashboard | null>(null);
  const [receivables, setReceivables] = useState<Receivable[]>([]);
  const [payables, setPayables] = useState<Payable[]>([]);
  const [reportRange, setReportRange] = useState({ from: "", to: "" });
  const [expenseForm, setExpenseForm] = useState({ category: "rent", amount: "0", note: "" });
  const [receivablePay, setReceivablePay] = useState<Record<string, string>>({});
  const [online, setOnline] = useState(true);
  const [syncInfo, setSyncInfo] = useState<SyncStatus | null>(null);
  const [offlineQueue, setOfflineQueue] = useState<{ client_operation_id: string; type: string; payload: unknown }[]>([]);
  const [activeWebsiteId, setActiveWebsiteId] = useState("");
  const website = websites.find((item) => item.id === activeWebsiteId) ?? websites[0];
  const [websiteForm, setWebsiteForm] = useState({ name: "", slug: "", copyMasterData: false });
  const [consolidated, setConsolidated] = useState<ConsolidatedReport | null>(null);
  const refreshTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const t = dictionaries[locale];
  const preset = brandPresets.find((item) => item.id === presetId) ?? defaultBrand;

  const navGroups = useMemo(
    () => [
      {
        title: t.accessCashier,
        links: [["pos", t.posCashier]],
      },
      {
        title: t.warehouseProduction,
        links: [
          ["warehouse", t.warehouseDashboard],
          ["recipes", t.recipes],
          ["master", t.masterData],
        ],
      },
      {
        title: t.ownerReports,
        links: [["reports", t.reports], ["sync", t.sync]],
      },
      {
        title: t.systemBrand,
        links: [
          ["users", t.users],
          ["settings", t.settings],
          ["brand", t.brandWebsite],
        ],
      },
    ],
    [t],
  );

  const viewTitles: Record<string, string> = {
    pos: t.posCashier,
    warehouse: t.warehouseDashboard,
    recipes: t.recipes,
    master: t.masterData,
    users: t.users,
    settings: t.settings,
    brand: t.brandWebsite,
    reports: t.reports,
    sync: t.sync,
  };

  const labels = useMemo(
    () => ({
      categories: t.categories,
      units: t.units,
      suppliers: t.suppliers,
      products: t.products,
      "raw-materials": t.rawMaterials,
    }),
    [t],
  );

  const applySession = useCallback(async (session: Session, preferredWebsiteId?: string) => {
    setWebsites(session.websites);
    setAccessToken(session.access_token);
    const stored = preferredWebsiteId ?? localStorage.getItem("mypos-active-website") ?? "";
    const currentWebsite =
      session.websites.find((item) => item.id === stored && item.active !== false) ??
      session.websites.find((item) => item.active !== false) ??
      session.websites[0];
    if (currentWebsite) {
      setActiveWebsiteId(currentWebsite.id);
      localStorage.setItem("mypos-active-website", currentWebsite.id);
    }
    if (currentWebsite) {
      setBrand(await getBrand(currentWebsite.id, session.access_token));
      setSettings(await getSettings(currentWebsite.id, session.access_token));
      setPayments((await listPaymentMethods(currentWebsite.id, session.access_token)).data);
      try {
        setUsers((await listWebsiteUsers(currentWebsite.id, session.access_token)).data);
        setUsersForbidden(false);
      } catch {
        setUsers([]);
        setUsersForbidden(true);
      }
      const entries = await Promise.all(
        resources.map(async (resource) => {
          try {
            const result = await listMasterData(currentWebsite.id, resource, session.access_token);
            return [resource, result.data.length] as const;
          } catch {
            return [resource, 0] as const;
          }
        }),
      );
      setCounts(Object.fromEntries(entries));
      try {
        setSummary(await getInventorySummary(currentWebsite.id, session.access_token));
        setStock((await listStock(currentWebsite.id, session.access_token)).data);
        setPurchases((await listPurchases(currentWebsite.id, session.access_token)).data);
        const supplierResult = await listMasterData(currentWebsite.id, "suppliers", session.access_token);
        setSuppliers(supplierResult.data);
        const productResult = await listMasterData(currentWebsite.id, "products", session.access_token);
        const rawResult = await listMasterData(currentWebsite.id, "raw-materials", session.access_token).catch(() => ({ data: [] }));
        setCatalog([
          ...productResult.data.map((item) => ({ ...item, itemType: "product" })),
          ...rawResult.data.map((item) => ({ ...item, itemType: "raw_material" })),
        ]);
      } catch {
        setSummary(null);
        setStock([]);
        setPurchases([]);
      }
      try {
        setCatalogItems((await listCatalog(currentWebsite.id, session.access_token)).data);
        setCurrentShift((await getCurrentShift(currentWebsite.id, session.access_token)).shift);
        setSales((await listSales(currentWebsite.id, session.access_token)).data);
      } catch {
        setCatalogItems([]);
        setCurrentShift(null);
        setSales([]);
      }
      try {
        setRecipes((await listRecipes(currentWebsite.id, session.access_token)).data);
        setProductions((await listProductions(currentWebsite.id, session.access_token)).data);
        setOpnameSessions((await listOpname(currentWebsite.id, session.access_token)).data);
      } catch {
        setRecipes([]);
        setProductions([]);
        setOpnameSessions([]);
      }
      try {
        setDashboard(await ownerDashboard(currentWebsite.id, "", "", session.access_token));
        const balances = await listReceivables(currentWebsite.id, session.access_token);
        setReceivables(balances.receivables);
        setPayables(balances.payables);
      } catch {
        setDashboard(null);
        setReceivables([]);
        setPayables([]);
      }
      try {
        setSyncInfo(await syncStatus(currentWebsite.id, session.access_token));
      } catch {
        setSyncInfo(null);
      }
    }
    // Refresh shortly before the access token expires so the session
    // continues without asking for the password again.
    if (refreshTimer.current) clearTimeout(refreshTimer.current);
    const refreshInMs = Math.max(5000, new Date(session.access_expires_at).getTime() - Date.now() - 60000);
    refreshTimer.current = setTimeout(() => {
      void refreshSession()
        .then(applySession)
        .catch(() => {
          setAccessToken("");
          setWebsites([]);
          setBrand(null);
          setSettings(null);
          setUsers([]);
          setPayments([]);
          setCounts({});
          setSummary(null);
          setStock([]);
          setPurchases([]);
        });
    }, refreshInMs);
  }, []);

  // Restore the session from the httpOnly refresh cookie after a reload.
  useEffect(() => {
    let cancelled = false;
    void refreshSession()
      .then(async (session) => {
        if (!cancelled) {
          await applySession(session);
          setStatus(dictionaries.en.sessionRestored);
        }
      })
      .catch(() => undefined)
      .finally(() => {
        if (!cancelled) setRestoring(false);
      });
    return () => {
      cancelled = true;
      if (refreshTimer.current) clearTimeout(refreshTimer.current);
    };
  }, [applySession]);

  async function onLogin(event: FormEvent) {
    event.preventDefault();
    setStatus(t.loading);
    try {
      const session = await login(email, password);
      await applySession(session);
      setPassword("");
      setStatus("");
    } catch {
      setStatus(t.error);
    }
  }

  async function onLogout() {
    try {
      await logout(accessToken);
    } catch {
      // The local session is cleared either way.
    }
    if (refreshTimer.current) clearTimeout(refreshTimer.current);
    setAccessToken("");
    setWebsites([]);
    setBrand(null);
    setSettings(null);
    setUsers([]);
    setPayments([]);
    setCounts({});
    setSummary(null);
    setStock([]);
    setPurchases([]);
    setStatus("");
  }




  const cartEntries = Object.entries(cart).filter(([, quantity]) => quantity > 0);
  const cartSubtotal = cartEntries.reduce((sum, [productId, quantity]) => {
    const item = catalogItems.find((entry) => entry.product_id === productId);
    return sum + (item ? item.price_minor * quantity : 0);
  }, 0);
  const cartTotal = Math.max(0, cartSubtotal - Number(posForm.discount || 0));

  async function reloadPOS() {
    if (!website || !accessToken) return;
    setCatalogItems((await listCatalog(website.id, accessToken)).data);
    setCurrentShift((await getCurrentShift(website.id, accessToken)).shift);
    setSales((await listSales(website.id, accessToken)).data);
  }

  async function onOpenShift(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    try {
      setCurrentShift(await openShift(website.id, Number(posForm.openingCash), accessToken));
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onCloseShift(event: FormEvent) {
    event.preventDefault();
    if (!website || !currentShift) return;
    try {
      await closeShift(website.id, currentShift.id, Number(posForm.countedCash), posForm.note, accessToken);
      setCurrentShift(null);
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onCheckout(event: FormEvent) {
    event.preventDefault();
    if (!website || cartEntries.length === 0) return;
    try {
      const sale = await checkout(
        website.id,
        {
          discount_minor: Number(posForm.discount || 0),
          items: cartEntries.map(([productId, quantity]) => ({
            product_id: productId,
            quantity_milli: quantity * 1000,
          })),
          payments: [{
            payment_method_id: posForm.paymentMethodId,
            amount_minor: cartTotal,
            tendered_minor: Number(posForm.tendered || 0),
          }],
        },
        accessToken,
      );
      setLastSale(sale);
      setCart({});
      await reloadPOS();
      setStatus(t.saved);
    } catch {
      // Offline or unreachable: queue the checkout with the prices the
      // cashier saw, so the server can flag a price change as a conflict
      // instead of silently selling at a different price.
      const operation = {
        client_operation_id: crypto.randomUUID(),
        type: "sale_checkout",
        payload: {
          discount_minor: Number(posForm.discount || 0),
          items: cartEntries.map(([productId, quantity]) => ({
            product_id: productId,
            quantity_milli: quantity * 1000,
            expected_unit_price_minor: catalogItems.find((item) => item.product_id === productId)?.price_minor,
          })),
          payments: [{
            payment_method_id: posForm.paymentMethodId,
            amount_minor: cartTotal,
            tendered_minor: Number(posForm.tendered || 0),
          }],
        },
      };
      const queue = [...offlineQueue, operation];
      setOfflineQueue(queue);
      localStorage.setItem("mypos-offline-queue", JSON.stringify(queue));
      setCart({});
      setStatus(t.queuedOffline);
    }
  }

  async function reloadSync() {
    if (!website || !accessToken) return;
    setSyncInfo(await syncStatus(website.id, accessToken));
  }

  async function onSyncNow() {
    if (!website || !accessToken) return;
    try {
      let clientDeviceId = localStorage.getItem("mypos-device-id");
      if (!clientDeviceId) {
        clientDeviceId = crypto.randomUUID();
        localStorage.setItem("mypos-device-id", clientDeviceId);
      }
      const device = await registerDevice(website.id, "Web browser", clientDeviceId, accessToken);
      if (offlineQueue.length > 0) {
        await syncBatch(website.id, device.id, offlineQueue, accessToken);
        setOfflineQueue([]);
        localStorage.setItem("mypos-offline-queue", "[]");
      }
      await reloadSync();
      await reloadPOS();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }


  async function reloadProduction() {
    if (!website || !accessToken) return;
    setRecipes((await listRecipes(website.id, accessToken)).data);
    setProductions((await listProductions(website.id, accessToken)).data);
    setOpnameSessions((await listOpname(website.id, accessToken)).data);
    await reloadInventory().catch(() => undefined);
  }

  async function onCreateRecipe(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    try {
      await createRecipe(website.id, {
        product_id: recipeForm.productId,
        yield_milli: Math.round(Number(recipeForm.yieldQuantity) * 1000),
        additional_cost_minor: Number(recipeForm.additionalCost),
        deduct_on_sale: recipeForm.deductOnSale,
        activate: true,
        items: [{
          raw_material_id: recipeForm.rawMaterialId,
          quantity_milli: Math.round(Number(recipeForm.ingredientQuantity) * 1000),
        }],
      }, accessToken);
      await reloadProduction();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onRunProduction(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    try {
      await runProduction(website.id, {
        recipe_id: productionForm.recipeId,
        batches_milli: Math.round(Number(productionForm.batches) * 1000),
        actual_yield_milli: Math.round(Number(productionForm.actualYield) * 1000),
        waste_milli: Math.round(Number(productionForm.waste) * 1000),
      }, accessToken);
      await reloadProduction();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onRecordWaste(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    const [itemType, itemId] = wasteForm.itemKey.split("|");
    try {
      await recordWaste(website.id, {
        item_type: itemType,
        item_id: itemId,
        quantity_milli: Math.round(Number(wasteForm.quantity) * 1000),
        reason: wasteForm.reason,
      }, accessToken);
      await reloadProduction();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onCreateOpname() {
    if (!website) return;
    try {
      await createOpname(website.id, accessToken);
      await reloadProduction();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onSaveCounts(session: OpnameSession) {
    if (!website) return;
    const counts = session.items
      .filter((item) => opnameCounts[item.id] !== undefined && opnameCounts[item.id] !== "")
      .map((item) => ({
        opname_item_id: item.id,
        counted_quantity_milli: Math.round(Number(opnameCounts[item.id]) * 1000),
      }));
    if (counts.length === 0) return;
    try {
      await countOpname(website.id, session.id, counts, accessToken);
      await reloadProduction();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onTransitionOpname(session: OpnameSession, action: string) {
    if (!website) return;
    try {
      await transitionOpname(website.id, session.id, action, accessToken);
      await reloadProduction();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }



  async function switchWebsite(websiteId: string) {
    // Switching the active website reloads every panel for that website;
    // cart, shift, and catalog never carry across websites.
    setCart({});
    setLastSale(null);
    await applySession({ access_token: accessToken, websites } as Session, websiteId);
  }

  async function refreshWebsites(preferredWebsiteId?: string) {
    const me = await fetch(`${process.env.NEXT_PUBLIC_API_BASE_URL ?? ""}/api/v1/me`, {
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((response) => response.json());
    await applySession({ access_token: accessToken, websites: me.websites } as Session, preferredWebsiteId);
  }

  async function reloadReports() {
    if (!website || !accessToken) return;
    setDashboard(await ownerDashboard(website.id, reportRange.from, reportRange.to, accessToken));
    const balances = await listReceivables(website.id, accessToken);
    setReceivables(balances.receivables);
    setPayables(balances.payables);
  }

  async function onRecordExpense(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    try {
      await recordExpense(website.id, {
        category: expenseForm.category,
        amount_minor: Number(expenseForm.amount),
        note: expenseForm.note,
      }, accessToken);
      await reloadReports();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onPayReceivable(receivable: Receivable) {
    if (!website) return;
    try {
      await payReceivable(website.id, receivable.id, Number(receivablePay[receivable.id] ?? 0), accessToken);
      await reloadReports();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function reloadInventory() {
    if (!website || !accessToken) return;
    setSummary(await getInventorySummary(website.id, accessToken));
    setStock((await listStock(website.id, accessToken)).data);
    setPurchases((await listPurchases(website.id, accessToken)).data);
  }

  async function onCreatePurchase(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    const [itemType, itemId] = newPurchase.itemKey.split("|");
    try {
      await createPurchase(
        website.id,
        {
          supplier_id: newPurchase.supplierId,
          items: [{
            item_type: itemType,
            item_id: itemId,
            quantity_ordered_milli: Math.round(Number(newPurchase.quantity) * 1000),
            unit_cost_minor: Number(newPurchase.unitCost),
          }],
        },
        accessToken,
      );
      await reloadInventory();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onReceiveRemaining(purchase: Purchase) {
    if (!website) return;
    const items = purchase.items
      .filter((item) => item.quantity_received_milli < item.quantity_ordered_milli)
      .map((item) => ({
        purchase_item_id: item.id,
        quantity_milli: item.quantity_ordered_milli - item.quantity_received_milli,
      }));
    if (items.length === 0) return;
    try {
      await receivePurchase(website.id, purchase.id, items, accessToken);
      await reloadInventory();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onPayPayable(purchase: Purchase) {
    if (!website || purchase.payable_minor <= 0) return;
    try {
      await payPurchase(website.id, purchase.id, purchase.payable_minor, accessToken);
      await reloadInventory();
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onSaveBrand(event: FormEvent) {
    event.preventDefault();
    if (!website || !brand) return;
    try {
      setBrand(await updateBrand(website.id, brand, accessToken));
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onSaveSettings(event: FormEvent) {
    event.preventDefault();
    if (!website || !settings) return;
    try {
      setSettings(await updateSettings(website.id, settings, accessToken));
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onAddUser(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    try {
      await createWebsiteUser(website.id, newUser, accessToken);
      setUsers((await listWebsiteUsers(website.id, accessToken)).data);
      setNewUser({ name: "", email: "", password: "", role: "cashier" });
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  async function onAddPayment(event: FormEvent) {
    event.preventDefault();
    if (!website) return;
    try {
      await createPaymentMethod(website.id, newPayment.name, newPayment.kind, accessToken);
      setPayments((await listPaymentMethods(website.id, accessToken)).data);
      setNewPayment({ name: "", kind: "cash" });
      setStatus(t.saved);
    } catch {
      setStatus(t.error);
    }
  }

  const shellStyle = {
    "--brand-accent": preset.accentColor,
    "--brand-accent-strong": preset.accentStrong,
    "--brand-accent-soft": preset.accentSoft,
  } as React.CSSProperties;

  if (!accessToken) {
    return (
      <div className="login-shell" style={shellStyle}>
        <main className="login-card">
          <div className="brand-block">
            <span className="brand-mark">{preset.initials}</span>
            <div>
              <div className="brand-name">{preset.name}</div>
              <div className="brand-domain">{preset.domain}</div>
            </div>
          </div>
          <h1>{t.login}</h1>
          <p className="lead">{t.tagline}</p>
          {restoring ? (
            <p role="status">{t.loading}</p>
          ) : (
            <form onSubmit={onLogin} className="form">
              <div className="field">
                <label htmlFor="email">{t.email}</label>
                <input id="email" value={email} onChange={(event) => setEmail(event.target.value)} type="email" required />
              </div>
              <div className="field">
                <label htmlFor="password">{t.password}</label>
                <input id="password" value={password} onChange={(event) => setPassword(event.target.value)} type="password" required />
              </div>
              <button className="button" type="submit">{t.login}</button>
              <p className="form-hint">{t.signInHint}</p>
              {status ? <p role="status">{status}</p> : null}
            </form>
          )}
          <label className="topbar-language">
            {t.language}
            <select value={locale} onChange={(event) => setLocale(event.target.value as Locale)}>
              <option value="en">{t.english}</option>
              <option value="id">{t.indonesian}</option>
            </select>
          </label>
        </main>
      </div>
    );
  }

  return (
    <div className="app-shell" style={shellStyle}>
      <a className="skip-link" href="#content">{t.skipToContent}</a>
      {navOpen ? <button className="scrim" aria-label={t.menu} onClick={() => setNavOpen(false)} /> : null}
      <aside className={navOpen ? "sidebar open" : "sidebar"}>
        <div className="brand-block">
          <span className="brand-mark">{preset.initials}</span>
          <div>
            <div className="brand-name">{preset.name}</div>
            <div className="brand-domain">{preset.domain}</div>
          </div>
        </div>
        <div className="brand-picker">
          <label htmlFor="brand-preset">{t.brandPreset}</label>
          <select id="brand-preset" value={presetId} onChange={(event) => setPresetId(event.target.value)}>
            {brandPresets.map((item) => (
              <option key={item.id} value={item.id}>{item.name}</option>
            ))}
          </select>
          <p className="caption muted">{t.activeBrand}: <strong>{preset.name}</strong></p>
        </div>
        <nav aria-label={t.menu}>
          {navGroups.map((group) => (
            <section key={group.title} className="nav-group" aria-label={group.title}>
              <h2 className="nav-group-title">{group.title}</h2>
              <ul className="nav-list">
                {group.links.map(([key, title]) => (
                  <li key={key}>
                    <button
                      type="button"
                      className="nav-link"
                      aria-current={view === key ? "page" : undefined}
                      onClick={() => {
                        setView(key);
                        setNavOpen(false);
                      }}
                    >
                      <span>{title}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </nav>
      </aside>

      <div className="main-column">
        <header className="topbar">
          <button className="menu-button" aria-expanded={navOpen} onClick={() => setNavOpen(!navOpen)}>
            {t.menu}
          </button>
          <div className="topbar-context">
            <strong>{preset.name}</strong>
            <span>{preset.domain}</span>
          </div>
          <button className="button" type="button" onClick={onLogout}>{t.logout}</button>
          <label className="topbar-language">
            {t.language}
            <select value={locale} onChange={(event) => setLocale(event.target.value as Locale)}>
              <option value="en">{t.english}</option>
              <option value="id">{t.indonesian}</option>
            </select>
          </label>
        </header>

        <main className="content" id="content">
          <h1>{viewTitles[view]}</h1>
          {website ? <p className="lead">{website.name} ({website.slug})</p> : null}
          {status ? <p role="status">{status}</p> : null}

          {view === "pos" && website ? (
            <section className="section panel">
              <h2>{t.pos}</h2>
              <h3>{t.shift}</h3>
              {currentShift ? (
                <>
                  <dl className="meta-grid">
                    <div className="meta-item"><dt>{t.openingCash}</dt><dd>{currentShift.opening_cash_minor}</dd></div>
                    <div className="meta-item"><dt>{t.cashSales}</dt><dd>{currentShift.cash_sales_minor}</dd></div>
                    <div className="meta-item"><dt>{t.expectedCash}</dt><dd>{currentShift.expected_cash_minor}</dd></div>
                  </dl>
                  <form onSubmit={onCloseShift} className="form">
                    <div className="field">
                      <label htmlFor="counted-cash">{t.countedCash}</label>
                      <input id="counted-cash" type="number" min="0" value={posForm.countedCash} onChange={(event) => setPosForm({ ...posForm, countedCash: event.target.value })} required />
                    </div>
                    <div className="field">
                      <label htmlFor="shift-note">{t.note}</label>
                      <input id="shift-note" value={posForm.note} onChange={(event) => setPosForm({ ...posForm, note: event.target.value })} />
                    </div>
                    <button className="button" type="submit">{t.closeShift}</button>
                  </form>
                </>
              ) : (
                <form onSubmit={onOpenShift} className="form">
                  <p>{t.noOpenShift}</p>
                  <div className="field">
                    <label htmlFor="opening-cash">{t.openingCash}</label>
                    <input id="opening-cash" type="number" min="0" value={posForm.openingCash} onChange={(event) => setPosForm({ ...posForm, openingCash: event.target.value })} required />
                  </div>
                  <button className="button" type="submit">{t.openShift}</button>
                </form>
              )}
              <h3>{t.catalog}</h3>
              <ul>
                {catalogItems.map((item) => (
                  <li key={item.product_id}>
                    {item.name} ({item.sku}) - {item.price_minor}
                    {item.track_stock ? ` - ${t.available}: ${item.available_milli / 1000}` : ""}
                    <button className="button" type="button" onClick={() => setCart({ ...cart, [item.product_id]: (cart[item.product_id] ?? 0) + 1 })}>{t.addToCart}</button>
                  </li>
                ))}
              </ul>
              <h3>{t.cart}</h3>
              <ul>
                {cartEntries.map(([productId, quantity]) => {
                  const item = catalogItems.find((entry) => entry.product_id === productId);
                  return (
                    <li key={productId}>
                      {item?.name} x {quantity} - {(item?.price_minor ?? 0) * quantity}
                      <button className="button" type="button" onClick={() => setCart({ ...cart, [productId]: Math.max(0, quantity - 1) })}>-</button>
                    </li>
                  );
                })}
              </ul>
              <form onSubmit={onCheckout} className="form">
                <div className="field">
                  <label htmlFor="pos-discount">{t.discount}</label>
                  <input id="pos-discount" type="number" min="0" value={posForm.discount} onChange={(event) => setPosForm({ ...posForm, discount: event.target.value })} />
                </div>
                <div className="field">
                  <label htmlFor="pos-payment">{t.paymentMethods}</label>
                  <select id="pos-payment" value={posForm.paymentMethodId} onChange={(event) => setPosForm({ ...posForm, paymentMethodId: event.target.value })} required>
                    <option value="" />
                    {payments.filter((method) => method.active).map((method) => (
                      <option key={method.id} value={method.id}>{method.name}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="pos-tendered">{t.tendered}</label>
                  <input id="pos-tendered" type="number" min="0" value={posForm.tendered} onChange={(event) => setPosForm({ ...posForm, tendered: event.target.value })} />
                </div>
                <p>{t.salesTotal}: {cartTotal}</p>
                <button className="button" type="submit">{t.checkout}</button>
              </form>
              {lastSale ? (
                <>
                  <h3>{t.receipt}</h3>
                  <div className="panel">
                    <p><strong>{lastSale.brand_name}</strong></p>
                    {lastSale.receipt_header ? <p>{lastSale.receipt_header}</p> : null}
                    <p>{lastSale.number} - {lastSale.cashier_name}</p>
                    <ul>
                      {lastSale.items.map((item) => (
                        <li key={item.id}>{item.product_name} x {item.quantity_milli / 1000} - {item.line_total_minor}</li>
                      ))}
                    </ul>
                    <p>{t.discount}: {lastSale.discount_minor}</p>
                    <p>{t.salesTotal}: {lastSale.total_minor}</p>
                    {lastSale.payments.map((payment, index) => (
                      <p key={index}>{payment.kind}: {payment.amount_minor} - {t.change}: {payment.change_minor}</p>
                    ))}
                    {lastSale.receipt_footer ? <p>{lastSale.receipt_footer}</p> : null}
                  </div>
                </>
              ) : null}
              <h3>{t.salesHistory}</h3>
              <ul>
                {sales.map((sale) => (
                  <li key={sale.id}>{sale.number} - {sale.status} - {sale.total_minor} - {sale.cashier_name}</li>
                ))}
              </ul>
            </section>
          ) : null}

          {view === "warehouse" && website && summary ? (
            <section className="section panel">
              <h2>{t.warehouseDashboard}</h2>
              <dl className="meta-grid">
                <div className="meta-item"><dt>{t.inventoryValue}</dt><dd>{summary.total_value_minor}</dd></div>
                <div className="meta-item"><dt>{t.lowStock}</dt><dd>{summary.low_stock_count}</dd></div>
                <div className="meta-item"><dt>{t.outOfStock}</dt><dd>{summary.out_of_stock_count}</dd></div>
                <div className="meta-item"><dt>{t.pendingPurchases}</dt><dd>{summary.pending_purchases}</dd></div>
                <div className="meta-item"><dt>{t.payable}</dt><dd>{summary.payable_minor}</dd></div>
              </dl>
              <h3>{t.stock}</h3>
              <ul>
                {stock.map((balance) => (
                  <li key={`${balance.item_type}-${balance.item_id}`}>
                    {balance.item_name} ({balance.sku}) - {t.quantity}: {balance.quantity_milli / 1000} - {t.inventoryValue}: {balance.value_minor}
                    {balance.low_stock ? ` - ${t.lowStock}` : ""}
                  </li>
                ))}
              </ul>
              <h3>{t.purchases}</h3>
              <ul>
                {purchases.map((purchase) => (
                  <li key={purchase.id}>
                    {purchase.number} - {purchase.supplier_name} - {purchase.status} - {t.payable}: {purchase.payable_minor}
                    {purchase.status === "ordered" || purchase.status === "partially_received" ? (
                      <button className="button" type="button" onClick={() => onReceiveRemaining(purchase)}>{t.receiveRemaining}</button>
                    ) : null}
                    {purchase.payable_minor > 0 ? (
                      <button className="button" type="button" onClick={() => onPayPayable(purchase)}>{t.payPayable}</button>
                    ) : null}
                  </li>
                ))}
              </ul>
              <form onSubmit={onCreatePurchase} className="form">
                <div className="field">
                  <label htmlFor="purchase-supplier">{t.supplier}</label>
                  <select id="purchase-supplier" value={newPurchase.supplierId} onChange={(event) => setNewPurchase({ ...newPurchase, supplierId: event.target.value })} required>
                    <option value="" />
                    {suppliers.map((supplier) => (
                      <option key={supplier.id} value={supplier.id}>{supplier.name}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="purchase-item">{t.item}</label>
                  <select id="purchase-item" value={newPurchase.itemKey} onChange={(event) => setNewPurchase({ ...newPurchase, itemKey: event.target.value })} required>
                    <option value="" />
                    {catalog.map((item) => (
                      <option key={`${item.itemType}-${item.id}`} value={`${item.itemType}|${item.id}`}>{item.name}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="purchase-quantity">{t.quantity}</label>
                  <input id="purchase-quantity" type="number" min="0.001" step="0.001" value={newPurchase.quantity} onChange={(event) => setNewPurchase({ ...newPurchase, quantity: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="purchase-unit-cost">{t.unitCost}</label>
                  <input id="purchase-unit-cost" type="number" min="0" value={newPurchase.unitCost} onChange={(event) => setNewPurchase({ ...newPurchase, unitCost: event.target.value })} required />
                </div>
                <button className="button" type="submit">{t.createPurchase}</button>
              </form>
            </section>
          ) : null}


          {view === "recipes" && website && summary ? (
            <section className="section panel">
              <h2>{t.recipes}</h2>
              <ul>
                {recipes.map((recipe) => (
                  <li key={recipe.id}>
                    {recipe.product_name} v{recipe.version} - {recipe.status} - HPP: {recipe.unit_cost_minor} - {t.margin}: {recipe.margin_minor}
                    {recipe.status !== "active" ? (
                      <button className="button" type="button" onClick={async () => { await activateRecipe(website.id, recipe.id, accessToken); await reloadProduction(); }}>{t.activate}</button>
                    ) : null}
                  </li>
                ))}
              </ul>
              <form onSubmit={onCreateRecipe} className="form">
                <div className="field">
                  <label htmlFor="recipe-product">{t.products}</label>
                  <select id="recipe-product" value={recipeForm.productId} onChange={(event) => setRecipeForm({ ...recipeForm, productId: event.target.value })} required>
                    <option value="" />
                    {catalog.filter((item) => item.itemType === "product").map((item) => (
                      <option key={item.id} value={item.id}>{item.name}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="recipe-material">{t.rawMaterials}</label>
                  <select id="recipe-material" value={recipeForm.rawMaterialId} onChange={(event) => setRecipeForm({ ...recipeForm, rawMaterialId: event.target.value })} required>
                    <option value="" />
                    {catalog.filter((item) => item.itemType === "raw_material").map((item) => (
                      <option key={item.id} value={item.id}>{item.name}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="recipe-yield">{t.yield}</label>
                  <input id="recipe-yield" type="number" min="0.001" step="0.001" value={recipeForm.yieldQuantity} onChange={(event) => setRecipeForm({ ...recipeForm, yieldQuantity: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="recipe-ingredient">{t.ingredientQuantity}</label>
                  <input id="recipe-ingredient" type="number" min="0.001" step="0.001" value={recipeForm.ingredientQuantity} onChange={(event) => setRecipeForm({ ...recipeForm, ingredientQuantity: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="recipe-additional">{t.additionalCost}</label>
                  <input id="recipe-additional" type="number" min="0" value={recipeForm.additionalCost} onChange={(event) => setRecipeForm({ ...recipeForm, additionalCost: event.target.value })} />
                </div>
                <label>
                  <input type="checkbox" checked={recipeForm.deductOnSale} onChange={(event) => setRecipeForm({ ...recipeForm, deductOnSale: event.target.checked })} />
                  {t.deductOnSale}
                </label>
                <button className="button" type="submit">{t.createRecipe}</button>
              </form>
              <h3>{t.production}</h3>
              <ul>
                {productions.map((production) => (
                  <li key={production.id}>{production.product_name} - {t.actualYield}: {production.actual_yield_milli / 1000} - {t.waste}: {production.waste_milli / 1000} - HPP: {production.unit_cost_minor}</li>
                ))}
              </ul>
              <form onSubmit={onRunProduction} className="form">
                <div className="field">
                  <label htmlFor="production-recipe">{t.recipes}</label>
                  <select id="production-recipe" value={productionForm.recipeId} onChange={(event) => setProductionForm({ ...productionForm, recipeId: event.target.value })} required>
                    <option value="" />
                    {recipes.map((recipe) => (
                      <option key={recipe.id} value={recipe.id}>{recipe.product_name} v{recipe.version}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="production-batches">{t.batches}</label>
                  <input id="production-batches" type="number" min="0.001" step="0.001" value={productionForm.batches} onChange={(event) => setProductionForm({ ...productionForm, batches: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="production-yield">{t.actualYield}</label>
                  <input id="production-yield" type="number" min="0" step="0.001" value={productionForm.actualYield} onChange={(event) => setProductionForm({ ...productionForm, actualYield: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="production-waste">{t.waste}</label>
                  <input id="production-waste" type="number" min="0" step="0.001" value={productionForm.waste} onChange={(event) => setProductionForm({ ...productionForm, waste: event.target.value })} />
                </div>
                <button className="button" type="submit">{t.runProduction}</button>
              </form>
              <h3>{t.waste}</h3>
              <form onSubmit={onRecordWaste} className="form">
                <div className="field">
                  <label htmlFor="waste-item">{t.item}</label>
                  <select id="waste-item" value={wasteForm.itemKey} onChange={(event) => setWasteForm({ ...wasteForm, itemKey: event.target.value })} required>
                    <option value="" />
                    {catalog.map((item) => (
                      <option key={`${item.itemType}-${item.id}`} value={`${item.itemType}|${item.id}`}>{item.name}</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="waste-quantity">{t.quantity}</label>
                  <input id="waste-quantity" type="number" min="0.001" step="0.001" value={wasteForm.quantity} onChange={(event) => setWasteForm({ ...wasteForm, quantity: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="waste-reason">{t.reason}</label>
                  <input id="waste-reason" value={wasteForm.reason} onChange={(event) => setWasteForm({ ...wasteForm, reason: event.target.value })} required />
                </div>
                <button className="button" type="submit">{t.recordWaste}</button>
              </form>
              <h3>{t.opname}</h3>
              <button className="button" type="button" onClick={onCreateOpname}>{t.createOpname}</button>
              {opnameSessions.map((session) => (
                <div key={session.id} className="panel">
                  <p>{session.status} - {t.variance}: {session.variance_value_minor}</p>
                  <ul>
                    {session.items.map((item) => (
                      <li key={item.id}>
                        {item.item_name} - {t.systemQuantity}: {item.system_quantity_milli / 1000}
                        {item.counted_quantity_milli !== undefined ? ` - ${t.countedQuantity}: ${item.counted_quantity_milli / 1000}` : ""}
                        {session.status === "counting" ? (
                          <input
                            type="number"
                            min="0"
                            step="0.001"
                            aria-label={`${t.countedQuantity} ${item.item_name}`}
                            value={opnameCounts[item.id] ?? ""}
                            onChange={(event) => setOpnameCounts({ ...opnameCounts, [item.id]: event.target.value })}
                          />
                        ) : null}
                      </li>
                    ))}
                  </ul>
                  {session.status === "counting" ? (
                    <>
                      <button className="button" type="button" onClick={() => onSaveCounts(session)}>{t.save}</button>
                      <button className="button" type="button" onClick={() => onTransitionOpname(session, "submit")}>{t.submit}</button>
                    </>
                  ) : null}
                  {session.status === "submitted" ? (
                    <button className="button" type="button" onClick={() => onTransitionOpname(session, "approve")}>{t.approve}</button>
                  ) : null}
                  {session.status === "approved" ? (
                    <button className="button" type="button" onClick={() => onTransitionOpname(session, "post")}>{t.post}</button>
                  ) : null}
                </div>
              ))}
            </section>
          ) : null}


          {view === "reports" && website ? (
            <section className="section panel">
              <h2>{t.reports}</h2>
              <form
                className="form"
                onSubmit={async (event) => {
                  event.preventDefault();
                  try {
                    await reloadReports();
                  } catch {
                    setStatus(t.error);
                  }
                }}
              >
                <div className="field">
                  <label htmlFor="report-from">{t.from}</label>
                  <input id="report-from" type="date" value={reportRange.from} onChange={(event) => setReportRange({ ...reportRange, from: event.target.value })} />
                </div>
                <div className="field">
                  <label htmlFor="report-to">{t.to}</label>
                  <input id="report-to" type="date" value={reportRange.to} onChange={(event) => setReportRange({ ...reportRange, to: event.target.value })} />
                </div>
                <button className="button" type="submit">{t.apply}</button>
                <button
                  className="button"
                  type="button"
                  onClick={async () => {
                    const response = await fetch(salesReportCsvUrl(website.id, reportRange.from, reportRange.to), {
                      headers: { Authorization: `Bearer ${accessToken}` },
                    });
                    const blob = await response.blob();
                    const url = URL.createObjectURL(blob);
                    const link = document.createElement("a");
                    link.href = url;
                    link.download = "sales-report.csv";
                    link.click();
                    URL.revokeObjectURL(url);
                  }}
                >
                  {t.exportCsv}
                </button>
              </form>
              {dashboard ? (
                <dl className="meta-grid">
                  <div className="meta-item"><dt>{t.netRevenue}</dt><dd>{dashboard.sales.net_revenue_minor}</dd></div>
                  <div className="meta-item"><dt>{t.grossProfit}</dt><dd>{dashboard.sales.gross_profit_minor}</dd></div>
                  <div className="meta-item"><dt>{t.operatingExpenses}</dt><dd>{dashboard.profit_loss.operating_expense_minor}</dd></div>
                  <div className="meta-item"><dt>{t.netProfit}</dt><dd>{dashboard.profit_loss.net_profit_minor}</dd></div>
                  <div className="meta-item"><dt>{t.cashBalance}</dt><dd>{dashboard.cash_balance_minor}</dd></div>
                  <div className="meta-item"><dt>{t.receivablesPayables}</dt><dd>{dashboard.receivables_minor} / {dashboard.payables_minor}</dd></div>
                  <div className="meta-item"><dt>{t.stock}</dt><dd>{dashboard.inventory_value_minor}</dd></div>
                  <div className="meta-item"><dt>{t.shift}</dt><dd>{dashboard.open_shifts}</dd></div>
                </dl>
              ) : (
                <p className="muted">{t.ownerOnly}</p>
              )}
              <h3>{t.recordExpense}</h3>
              <form onSubmit={onRecordExpense} className="form">
                <div className="field">
                  <label htmlFor="expense-category">{t.expenseCategory}</label>
                  <select id="expense-category" value={expenseForm.category} onChange={(event) => setExpenseForm({ ...expenseForm, category: event.target.value })}>
                    <option value="salary">salary</option>
                    <option value="rent">rent</option>
                    <option value="utilities">utilities</option>
                    <option value="transport">transport</option>
                    <option value="other">other</option>
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="expense-amount">{t.amount}</label>
                  <input id="expense-amount" type="number" min="1" value={expenseForm.amount} onChange={(event) => setExpenseForm({ ...expenseForm, amount: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="expense-note">{t.note}</label>
                  <input id="expense-note" value={expenseForm.note} onChange={(event) => setExpenseForm({ ...expenseForm, note: event.target.value })} />
                </div>
                <button className="button" type="submit">{t.recordExpense}</button>
              </form>
              <h3>{t.receivablesPayables}</h3>
              <ul>
                {receivables.map((receivable) => (
                  <li key={receivable.id}>
                    {receivable.customer_name} - {t.remaining}: {receivable.remaining_minor} - {receivable.status}
                    {receivable.due_date ? ` - ${t.dueDate}: ${receivable.due_date}` : ""}
                    {receivable.remaining_minor > 0 ? (
                      <>
                        <input
                          type="number"
                          min="1"
                          aria-label={`${t.pay} ${receivable.customer_name}`}
                          value={receivablePay[receivable.id] ?? ""}
                          onChange={(event) => setReceivablePay({ ...receivablePay, [receivable.id]: event.target.value })}
                        />
                        <button className="button" type="button" onClick={() => onPayReceivable(receivable)}>{t.pay}</button>
                      </>
                    ) : null}
                  </li>
                ))}
                {payables.map((payable) => (
                  <li key={payable.purchase_id}>{payable.supplier_name} ({payable.number}) - {t.remaining}: {payable.remaining_minor}</li>
                ))}
              </ul>
            </section>
          ) : null}

          {view === "sync" && website ? (
            <section className="section panel">
              <h2>{t.sync}</h2>
              <p className="muted">
                {online ? t.onlineLabel : t.offlineLabel} - {t.queuedOperations}: {offlineQueue.length}
                {syncInfo ? ` - ${t.conflicts}: ${syncInfo.counts.conflict ?? 0}` : ""}
              </p>
              <button className="button" type="button" onClick={onSyncNow}>{t.syncNow}</button>
              <h3>{t.queuedOperations}</h3>
              <ul>
                {offlineQueue.map((operation) => (
                  <li key={operation.client_operation_id}>{operation.type} - {operation.client_operation_id}</li>
                ))}
              </ul>
              <h3>{t.conflicts}</h3>
              <ul>
                {(syncInfo?.conflicts ?? []).map((operation) => (
                  <li key={operation.id}>
                    {operation.type} - {operation.reason}
                    <button
                      className="button"
                      type="button"
                      onClick={async () => {
                        await resolveSyncOperation(website.id, operation.id, "retry", accessToken);
                        await reloadSync();
                      }}
                    >
                      {t.retry}
                    </button>
                    <button
                      className="button"
                      type="button"
                      onClick={async () => {
                        await resolveSyncOperation(website.id, operation.id, "discard", accessToken);
                        await reloadSync();
                      }}
                    >
                      {t.discard}
                    </button>
                  </li>
                ))}
              </ul>
              <h3>{t.devices}</h3>
              <ul>
                {(syncInfo?.devices ?? []).map((device) => (
                  <li key={device.id}>
                    {device.name} ({device.platform}) - {device.last_seen_at}
                    {device.revoked_at ? ` - ${t.discard}` : (
                      <button
                        className="button"
                        type="button"
                        onClick={async () => {
                          await revokeDevice(website.id, device.id, accessToken);
                          await reloadSync();
                        }}
                      >
                        {t.discard}
                      </button>
                    )}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}

          {view === "brand" && website ? (
            <section className="section panel">
              <h2>{t.activeWebsite}: {website.name}</h2>
              <form
                className="form"
                onSubmit={async (event) => {
                  event.preventDefault();
                  try {
                    const created = await createWebsite(websiteForm.name, websiteForm.slug, accessToken);
                    await refreshWebsites(created.website.id);
                    setStatus(t.saved);
                  } catch {
                    setStatus(t.error);
                  }
                }}
              >
                <div className="field">
                  <label htmlFor="website-name">{t.websiteName}</label>
                  <input id="website-name" value={websiteForm.name} onChange={(event) => setWebsiteForm({ ...websiteForm, name: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="website-slug">{t.websiteSlug}</label>
                  <input id="website-slug" value={websiteForm.slug} onChange={(event) => setWebsiteForm({ ...websiteForm, slug: event.target.value })} required />
                </div>
                <label>
                  <input type="checkbox" checked={websiteForm.copyMasterData} onChange={(event) => setWebsiteForm({ ...websiteForm, copyMasterData: event.target.checked })} /> {t.copyMasterData}
                </label>
                <button className="button" type="submit">{t.createWebsite}</button>
                <button
                  className="button"
                  type="button"
                  onClick={async () => {
                    try {
                      const created = await duplicateWebsite(website.id, websiteForm.name, websiteForm.slug, websiteForm.copyMasterData, accessToken);
                      await refreshWebsites(created.website.id);
                      setStatus(t.saved);
                    } catch {
                      setStatus(t.error);
                    }
                  }}
                >
                  {t.duplicateWebsite}
                </button>
              </form>
              <div className="form">
                <button
                  className="button"
                  type="button"
                  onClick={async () => {
                    const config = await exportConfig(website.id, accessToken);
                    const blob = new Blob([JSON.stringify(config, null, 2)], { type: "application/json" });
                    const url = URL.createObjectURL(blob);
                    const link = document.createElement("a");
                    link.href = url;
                    link.download = `${website.slug}-config.json`;
                    link.click();
                    URL.revokeObjectURL(url);
                  }}
                >
                  {t.exportConfig}
                </button>
                <label className="button">
                  {t.importConfig}
                  <input
                    type="file"
                    accept="application/json"
                    hidden
                    onChange={async (event) => {
                      const file = event.target.files?.[0];
                      if (!file) return;
                      try {
                        await importConfig(website.id, JSON.parse(await file.text()), accessToken);
                        await refreshWebsites(website.id);
                        setStatus(t.saved);
                      } catch {
                        setStatus(t.error);
                      }
                    }}
                  />
                </label>
                <button
                  className="button"
                  type="button"
                  onClick={async () => {
                    await setWebsiteArchived(website.id, website.active !== false, accessToken);
                    await refreshWebsites();
                  }}
                >
                  {website.active === false ? t.unarchiveWebsite : t.archiveWebsite}
                </button>
                <button
                  className="button"
                  type="button"
                  onClick={async () => setConsolidated(await consolidatedReport(accessToken))}
                >
                  {t.consolidated}
                </button>
              </div>
              {consolidated ? (
                <ul>
                  {consolidated.websites.map((item) => (
                    <li key={item.website_id}>
                      {item.name} ({item.slug}) - {item.transactions} - {item.net_revenue_minor} - {item.net_profit_minor}
                    </li>
                  ))}
                  <li>{t.consolidated}: {consolidated.totals.transactions} - {consolidated.totals.net_revenue_minor} - {consolidated.totals.net_profit_minor}</li>
                </ul>
              ) : null}
            </section>
          ) : null}
          {view === "brand" && website && brand ? (
            <section className="section panel">
              <h2>{t.brandWebsite}</h2>
              <form onSubmit={onSaveBrand} className="form">
                <div className="field">
                  <label htmlFor="brand-name">{t.name}</label>
                  <input id="brand-name" value={brand.name} onChange={(event) => setBrand({ ...brand, name: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="brand-initials">{t.initials}</label>
                  <input id="brand-initials" value={brand.initials} maxLength={4} onChange={(event) => setBrand({ ...brand, initials: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="brand-tagline">{t.taglineLabel}</label>
                  <input id="brand-tagline" value={brand.tagline} onChange={(event) => setBrand({ ...brand, tagline: event.target.value })} />
                </div>
                <div className="field">
                  <label htmlFor="brand-accent">{t.accentColor}</label>
                  <input id="brand-accent" type="color" value={brand.accent_color} onChange={(event) => setBrand({ ...brand, accent_color: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="brand-receipt-header">{t.receiptHeader}</label>
                  <input id="brand-receipt-header" value={brand.receipt_header} onChange={(event) => setBrand({ ...brand, receipt_header: event.target.value })} />
                </div>
                <div className="field">
                  <label htmlFor="brand-receipt-footer">{t.receiptFooter}</label>
                  <input id="brand-receipt-footer" value={brand.receipt_footer} onChange={(event) => setBrand({ ...brand, receipt_footer: event.target.value })} />
                </div>
                <button className="button" type="submit">{t.save}</button>
              </form>
            </section>
          ) : null}

          {view === "settings" && website && settings ? (
            <section className="section panel">
              <h2>{t.settings}</h2>
              <form onSubmit={onSaveSettings} className="form">
                <div className="field">
                  <label htmlFor="tax-enabled">{t.taxEnabled}</label>
                  <input id="tax-enabled" type="checkbox" checked={settings.tax_enabled} onChange={(event) => setSettings({ ...settings, tax_enabled: event.target.checked })} />
                </div>
                <div className="field">
                  <label htmlFor="tax-rate">{t.taxRate}</label>
                  <input id="tax-rate" type="number" min={0} max={10000} value={settings.tax_rate_bps} onChange={(event) => setSettings({ ...settings, tax_rate_bps: Number(event.target.value) })} />
                </div>
                <div className="field">
                  <label htmlFor="negative-stock">{t.allowNegativeStock}</label>
                  <input id="negative-stock" type="checkbox" checked={settings.allow_negative_stock} onChange={(event) => setSettings({ ...settings, allow_negative_stock: event.target.checked })} />
                </div>
                <div className="field">
                  <label htmlFor="require-shift">{t.requireShift}</label>
                  <input id="require-shift" type="checkbox" checked={settings.require_shift} onChange={(event) => setSettings({ ...settings, require_shift: event.target.checked })} />
                </div>
                <div className="field">
                  <label htmlFor="low-stock">{t.lowStockThreshold}</label>
                  <input id="low-stock" type="number" min={0} value={settings.low_stock_threshold} onChange={(event) => setSettings({ ...settings, low_stock_threshold: Number(event.target.value) })} />
                </div>
                <button className="button" type="submit">{t.save}</button>
              </form>
              <h3>{t.paymentMethods}</h3>
              <ul>
                {payments.map((method) => (
                  <li key={method.id}>{method.name} ({method.kind}){method.active ? "" : ` - ${t.active}: 0`}</li>
                ))}
              </ul>
              <form onSubmit={onAddPayment} className="form">
                <div className="field">
                  <label htmlFor="payment-name">{t.name}</label>
                  <input id="payment-name" value={newPayment.name} onChange={(event) => setNewPayment({ ...newPayment, name: event.target.value })} required />
                </div>
                <div className="field">
                  <label htmlFor="payment-kind">{t.paymentMethods}</label>
                  <select id="payment-kind" value={newPayment.kind} onChange={(event) => setNewPayment({ ...newPayment, kind: event.target.value })}>
                    <option value="cash">cash</option>
                    <option value="card">card</option>
                    <option value="transfer">transfer</option>
                    <option value="ewallet">ewallet</option>
                    <option value="qris">qris</option>
                    <option value="other">other</option>
                  </select>
                </div>
                <button className="button" type="submit">{t.addPaymentMethod}</button>
              </form>
            </section>
          ) : null}

          {view === "users" && website ? (
            <section className="section panel">
              <h2>{t.users}</h2>
              {usersForbidden ? <p className="muted">{t.ownerOnly}</p> : null}
              <ul>
                {users.map((user) => (
                  <li key={user.id}>{user.name} ({user.email}) - {user.role}{user.active ? "" : ` - ${t.active}: 0`}</li>
                ))}
              </ul>
              {!usersForbidden ? (
                <form onSubmit={onAddUser} className="form">
                  <div className="field">
                    <label htmlFor="new-user-name">{t.name}</label>
                    <input id="new-user-name" value={newUser.name} onChange={(event) => setNewUser({ ...newUser, name: event.target.value })} required />
                  </div>
                  <div className="field">
                    <label htmlFor="new-user-email">{t.email}</label>
                    <input id="new-user-email" type="email" value={newUser.email} onChange={(event) => setNewUser({ ...newUser, email: event.target.value })} required />
                  </div>
                  <div className="field">
                    <label htmlFor="new-user-password">{t.initialPassword}</label>
                    <input id="new-user-password" type="password" minLength={8} value={newUser.password} onChange={(event) => setNewUser({ ...newUser, password: event.target.value })} required />
                  </div>
                  <div className="field">
                    <label htmlFor="new-user-role">{t.role}</label>
                    <select id="new-user-role" value={newUser.role} onChange={(event) => setNewUser({ ...newUser, role: event.target.value as WebsiteUser["role"] })}>
                      <option value="owner">{t.owner}</option>
                      <option value="warehouse_admin">{t.warehouseAdmin}</option>
                      <option value="cashier">{t.cashier}</option>
                    </select>
                  </div>
                  <button className="button" type="submit">{t.addUser}</button>
                </form>
              ) : null}
            </section>
          ) : null}

          {view === "master" ? (
          <section className="section">
            <h2>{t.masterData}</h2>
            <div className="page-grid">
              {resources.map((resource) => (
                <article key={resource} className="card page-card">
                  <h3>{labels[resource]}</h3>
                  <p className="muted">{t.foundation}</p>
                  <div className="page-card-meta">
                    <span>{t.masterData}</span>
                    <strong>{counts[resource] ?? 0}</strong>
                  </div>
                </article>
              ))}
            </div>
          </section>
          ) : null}
        </main>

        <footer className="footer">
          <span>{preset.name}</span>
          <span className="muted">{preset.domain}</span>
        </footer>
      </div>

      <nav className="bottom-bar" aria-label={t.menu}>
        <button type="button" className="bottom-bar-link" aria-current={view === "pos" ? "page" : undefined} onClick={() => setView("pos")}>{t.posCashier}</button>
        <button type="button" className="bottom-bar-link" aria-current={view === "warehouse" ? "page" : undefined} onClick={() => setView("warehouse")}>{t.warehouseDashboard}</button>
        <button type="button" className="bottom-bar-link" aria-current={view === "recipes" ? "page" : undefined} onClick={() => setView("recipes")}>{t.recipes}</button>
        <button type="button" className="bottom-bar-link" aria-current={view === "master" ? "page" : undefined} onClick={() => setView("master")}>{t.masterData}</button>
        <button type="button" className="bottom-bar-menu" onClick={() => setNavOpen(true)}>{t.menu}</button>
      </nav>
    </div>
  );
}
