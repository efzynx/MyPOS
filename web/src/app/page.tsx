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

// Money is stored in minor units; the interface always shows Rupiah.
function money(minor: number): string {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format((minor ?? 0) / 100).replace(/^Rp\s?/, "Rp ");
}
function rupiahInput(minorValue: string): string {
  const value = Number(minorValue || 0);
  return value === 0 ? "0" : String(value / 100);
}
function toMinor(rupiahValue: string): string {
  return String(Math.round(Number(rupiahValue || 0) * 100));
}

export default function HomePage() {
  const [locale, setLocale] = useState<Locale>("en");
  const [presetId, setPresetId] = useState<string>(defaultBrand.id);
  const [navOpen, setNavOpen] = useState(false);
  const [view, setView] = useState("pos");
  const [restoring, setRestoring] = useState(true);
  const [email, setEmail] = useState("owner@demo.mypos.local");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [posSearch, setPosSearch] = useState("");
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
    async function withRetry<T>(load: () => Promise<T>): Promise<T> {
      try {
        return await load();
      } catch {
        await new Promise((resolve) => setTimeout(resolve, 1200));
        return load();
      }
    }
    setWebsites(session.websites);
    setAccessToken(session.access_token);
    setStatus("");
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
      const wid = currentWebsite.id;
      const token = session.access_token;
      // Load panels in parallel: sequential requests over a slow connection
      // left later panels empty long after the shell appeared.
      await Promise.all([
        (async () => { try { setBrand(await withRetry(() => getBrand(wid, token))); } catch { setBrand(null); } })(),
        (async () => { try { setSettings(await withRetry(() => getSettings(wid, token))); } catch { setSettings(null); } })(),
        (async () => {
          try {
            const methods = (await withRetry(() => listPaymentMethods(wid, token))).data;
            setPayments(methods);
            const firstActive = methods.find((method) => method.active);
            if (firstActive) {
              setPosForm((form) => (form.paymentMethodId ? form : { ...form, paymentMethodId: firstActive.id }));
            }
          } catch { setPayments([]); }
        })(),
        (async () => {
          try {
            setUsers((await withRetry(() => listWebsiteUsers(wid, token))).data);
            setUsersForbidden(false);
          } catch {
            setUsers([]);
            setUsersForbidden(true);
          }
        })(),
        (async () => {
          const entries = await Promise.all(
            resources.map(async (resource) => {
              try {
                const result = await withRetry(() => listMasterData(wid, resource, token));
                return [resource, result.data.length] as const;
              } catch {
                return [resource, 0] as const;
              }
            }),
          );
          setCounts(Object.fromEntries(entries));
        })(),
        (async () => { try { setSummary(await withRetry(() => getInventorySummary(wid, token))); } catch { setSummary(null); } })(),
        (async () => { try { setStock((await withRetry(() => listStock(wid, token))).data); } catch { setStock([]); } })(),
        (async () => { try { setPurchases((await withRetry(() => listPurchases(wid, token))).data); } catch { setPurchases([]); } })(),
        (async () => {
          try {
            const supplierResult = await withRetry(() => listMasterData(wid, "suppliers", token));
            setSuppliers(supplierResult.data);
          } catch { setSuppliers([]); }
        })(),
        (async () => {
          const productResult = await withRetry(() => listMasterData(wid, "products", token)).catch(() => ({ data: [] as Array<{ id: string; name: string }> }));
          const rawResult = await withRetry(() => listMasterData(wid, "raw-materials", token)).catch(() => ({ data: [] as Array<{ id: string; name: string }> }));
          setCatalog([
            ...productResult.data.map((item) => ({ ...item, itemType: "product" })),
            ...rawResult.data.map((item) => ({ ...item, itemType: "raw_material" })),
          ]);
        })(),
        (async () => { try { setCatalogItems((await withRetry(() => listCatalog(wid, token))).data); } catch { setCatalogItems([]); } })(),
        (async () => { try { setCurrentShift((await withRetry(() => getCurrentShift(wid, token))).shift); } catch { setCurrentShift(null); } })(),
        (async () => { try { setSales((await withRetry(() => listSales(wid, token))).data); } catch { setSales([]); } })(),
        (async () => { try { setRecipes((await withRetry(() => listRecipes(wid, token))).data); } catch { setRecipes([]); } })(),
        (async () => { try { setProductions((await withRetry(() => listProductions(wid, token))).data); } catch { setProductions([]); } })(),
        (async () => { try { setOpnameSessions((await withRetry(() => listOpname(wid, token))).data); } catch { setOpnameSessions([]); } })(),
        (async () => { try { setDashboard(await withRetry(() => ownerDashboard(wid, "", "", token))); } catch { setDashboard(null); } })(),
        (async () => {
          try {
            const balances = await withRetry(() => listReceivables(wid, token));
            setReceivables(balances.receivables);
            setPayables(balances.payables);
          } catch {
            setReceivables([]);
            setPayables([]);
          }
        })(),
        (async () => { try { setSyncInfo(await withRetry(() => syncStatus(wid, token))); } catch { setSyncInfo(null); } })(),
      ]);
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
  const cartDiscount = Math.min(cartSubtotal, Number(posForm.discount || 0));
  const cartTaxable = Math.max(0, cartSubtotal - cartDiscount);
  const cartTax = settings?.tax_enabled
    ? Math.round((cartTaxable * settings.tax_rate_bps) / 10000)
    : 0;
  const cartService = settings?.service_charge_enabled
    ? Math.round((cartTaxable * settings.service_charge_bps) / 10000)
    : 0;
  const cartBeforeRounding = cartTaxable + cartTax + cartService;
  const cartTotal = settings && settings.rounding_minor > 1
    ? Math.round(cartBeforeRounding / settings.rounding_minor) * settings.rounding_minor
    : cartBeforeRounding;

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
    "--brand-accent": brand?.accent_color ?? preset.accentColor,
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
              <div className="brand-domain">{t.tagline}</div>
            </div>
          </div>
          <div>
            <h1>{t.login}</h1>
            <p className="lead">{t.signInHint}</p>
          </div>
          {restoring ? (
            <p role="status" className="muted">{t.loading}</p>
          ) : (
            <form onSubmit={onLogin} className="form">
              <div className="field">
                <label htmlFor="email">{t.email}</label>
                <input id="email" value={email} onChange={(event) => setEmail(event.target.value)} type="email" required />
              </div>
              <div className="field">
                <label htmlFor="password">{t.password}</label>
                <div className="password-wrap">
                  <input id="password" value={password} onChange={(event) => setPassword(event.target.value)} type={showPassword ? "text" : "password"} required />
                  <button className="button secondary" type="button" onClick={() => setShowPassword(!showPassword)}>
                    {showPassword ? t.hidePassword : t.showPassword}
                  </button>
                </div>
              </div>
              <button className="button button-block" type="submit">{t.login}</button>
              {status ? <p role="status">{status}</p> : null}
            </form>
          )}
          <div className="field">
            <label htmlFor="login-language">{t.language}</label>
            <select id="login-language" value={locale} onChange={(event) => setLocale(event.target.value as Locale)}>
              <option value="en">{t.english}</option>
              <option value="id">{t.indonesian}</option>
            </select>
          </div>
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
          <span className="brand-mark">{brand?.initials ?? preset.initials}</span>
          <div>
            <div className="brand-name">{brand?.name ?? preset.name}</div>
            <div className="brand-domain">{website?.name ?? ""}</div>
          </div>
        </div>
        <div className="website-switcher">
          <label htmlFor="active-website">{t.activeWebsite}</label>
          <select
            id="active-website"
            value={website?.id ?? ""}
            onChange={(event) => switchWebsite(event.target.value)}
          >
            {websites.map((item) => (
              <option key={item.id} value={item.id}>
                {item.name}{item.active === false ? " (archived)" : ""}
              </option>
            ))}
          </select>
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
                        window.scrollTo({ top: 0 });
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
        <div className="sidebar-user">
          <span className="badge ok">{online ? t.onlineLabel : t.offlineLabel}</span>
          <span className="caption">{t.queuedOperations}: {offlineQueue.length}</span>
        </div>
      </aside>

      <div className="main-column">
        <header className="topbar">
          <button className="menu-button" aria-expanded={navOpen} onClick={() => setNavOpen(!navOpen)}>
            {t.menu}
          </button>
          <div className="topbar-context">
            <strong>{website?.name ?? ""}</strong>
            <span>{brand?.name ?? preset.name}</span>
          </div>
          <div className="topbar-actions">
            <label className="topbar-language">
              {t.language}
              <select value={locale} onChange={(event) => setLocale(event.target.value as Locale)}>
                <option value="en">{t.english}</option>
                <option value="id">{t.indonesian}</option>
              </select>
            </label>
            <button className="button secondary" type="button" onClick={onLogout}>{t.logout}</button>
          </div>
        </header>

        <main className="content" id="content">
          <div className="page-head">
            <div>
              <h1>{viewTitles[view]}</h1>
              {website ? <p className="lead">{website.name}</p> : null}
            </div>
            <span className={online ? "badge ok" : "badge warn"}>{online ? t.onlineLabel : t.offlineLabel}</span>
          </div>
          {status ? <p role="status" className={status === t.error ? "status-banner error" : "status-banner"}>{status}</p> : null}

          {view === "pos" && website ? (
            <div className="stack">
              <section className="panel shift-bar">
                <div>
                  <h2>{t.shift}</h2>
                  {currentShift ? (
                    <dl className="meta-grid" style={{ margin: 0 }}>
                      <div className="meta-item"><dt>{t.openingCash}</dt><dd>{money(currentShift.opening_cash_minor)}</dd></div>
                      <div className="meta-item"><dt>{t.cashSales}</dt><dd>{money(currentShift.cash_sales_minor)}</dd></div>
                      <div className="meta-item"><dt>{t.expectedCash}</dt><dd>{money(currentShift.expected_cash_minor)}</dd></div>
                    </dl>
                  ) : (
                    <p><span className="badge warn">{t.noOpenShift}</span></p>
                  )}
                </div>
                {currentShift ? (
                  <form onSubmit={onCloseShift} className="button-row">
                    <div className="field">
                      <label htmlFor="counted-cash">{t.countedCash}</label>
                      <input id="counted-cash" type="number" min="0" value={rupiahInput(posForm.countedCash)} onChange={(event) => setPosForm({ ...posForm, countedCash: toMinor(event.target.value) })} required />
                    </div>
                    <div className="field">
                      <label htmlFor="shift-note">{t.note}</label>
                      <input id="shift-note" value={posForm.note} onChange={(event) => setPosForm({ ...posForm, note: event.target.value })} />
                    </div>
                    <button className="button secondary" type="submit">{t.closeShift}</button>
                  </form>
                ) : (
                  <form onSubmit={onOpenShift} className="button-row">
                    <div className="field">
                      <label htmlFor="opening-cash">{t.openingCash}</label>
                      <input id="opening-cash" type="number" min="0" value={rupiahInput(posForm.openingCash)} onChange={(event) => setPosForm({ ...posForm, openingCash: toMinor(event.target.value) })} required />
                    </div>
                    <button className="button" type="submit">{t.openShift}</button>
                  </form>
                )}
              </section>

              <div className="pos-layout">
                <section className="panel">
                  <div className="toolbar">
                    <div className="field search-field">
                      <label htmlFor="pos-search">{t.searchProducts}</label>
                      <input id="pos-search" value={posSearch} onChange={(event) => setPosSearch(event.target.value)} placeholder={t.searchProducts} />
                    </div>
                  </div>
                  {catalogItems.filter((item) => item.name.toLowerCase().includes(posSearch.toLowerCase()) || item.sku.toLowerCase().includes(posSearch.toLowerCase())).length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.catalog}</div>
                  ) : (
                    <div className="product-grid">
                      {catalogItems
                        .filter((item) => item.name.toLowerCase().includes(posSearch.toLowerCase()) || item.sku.toLowerCase().includes(posSearch.toLowerCase()))
                        .map((item) => {
                          const outOfStock = item.track_stock && item.available_milli <= 0 && !(settings?.allow_negative_stock);
                          return (
                            <article key={item.product_id} className="product-card">
                              <span className="name">{item.name}</span>
                              <span className="caption">{item.sku}</span>
                              <span className="price">{money(item.price_minor)}</span>
                              {item.track_stock ? (
                                outOfStock
                                  ? <span className="badge danger">{t.outOfStockLabel}</span>
                                  : <span className="caption">{t.available}: {item.available_milli / 1000}</span>
                              ) : null}
                              <button
                                className="button secondary"
                                type="button"
                                disabled={outOfStock}
                                onClick={() => setCart({ ...cart, [item.product_id]: (cart[item.product_id] ?? 0) + 1 })}
                              >
                                {t.addToCart}
                              </button>
                            </article>
                          );
                        })}
                    </div>
                  )}
                </section>

                <aside className="panel cart-panel">
                  <h2>{t.cart}</h2>
                  {cartEntries.length === 0 ? (
                    <div className="empty"><strong>{t.cartEmpty}</strong></div>
                  ) : (
                    <div className="cart-lines">
                      {cartEntries.map(([productId, quantity]) => {
                        const item = catalogItems.find((entry) => entry.product_id === productId);
                        return (
                          <div key={productId} className="cart-line">
                            <div>
                              <div>{item?.name}</div>
                              <span className="caption">{money(item?.price_minor ?? 0)}</span>
                            </div>
                            <span className="qty-control">
                              <button type="button" aria-label="-" onClick={() => setCart({ ...cart, [productId]: Math.max(0, quantity - 1) })}>-</button>
                              <strong>{quantity}</strong>
                              <button type="button" aria-label="+" onClick={() => setCart({ ...cart, [productId]: quantity + 1 })}>+</button>
                            </span>
                            <strong>{money((item?.price_minor ?? 0) * quantity)}</strong>
                          </div>
                        );
                      })}
                    </div>
                  )}
                  <form onSubmit={onCheckout} className="form">
                    <div className="field">
                      <label htmlFor="pos-discount">{t.discount}</label>
                      <input id="pos-discount" type="number" min="0" value={rupiahInput(posForm.discount)} onChange={(event) => setPosForm({ ...posForm, discount: toMinor(event.target.value) })} />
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
                      <input id="pos-tendered" type="number" min="0" value={rupiahInput(posForm.tendered)} onChange={(event) => setPosForm({ ...posForm, tendered: toMinor(event.target.value) })} />
                    </div>
                    <div className="totals">
                      <div className="row"><span>{t.subtotal}</span><span>{money(cartSubtotal)}</span></div>
                      {cartDiscount > 0 ? <div className="row"><span>{t.discount}</span><span>-{money(cartDiscount)}</span></div> : null}
                      {cartTax > 0 ? <div className="row"><span>{t.tax}</span><span>{money(cartTax)}</span></div> : null}
                      {cartService > 0 ? <div className="row"><span>{t.serviceCharge}</span><span>{money(cartService)}</span></div> : null}
                      <div className="row grand"><span>{t.salesTotal}</span><span>{money(cartTotal)}</span></div>
                      {Number(posForm.tendered || 0) > cartTotal ? (
                        <div className="row"><span>{t.change}</span><span>{money(Number(posForm.tendered || 0) - cartTotal)}</span></div>
                      ) : null}
                    </div>
                    <button className="button button-block" type="submit" disabled={cartEntries.length === 0}>{t.checkout}</button>
                  </form>
                  {lastSale ? (
                    <div className="receipt" style={{ marginTop: 18 }}>
                      <strong>{lastSale.brand_name}</strong>
                      {lastSale.receipt_header ? <span>{lastSale.receipt_header}</span> : null}
                      <span className="caption">{lastSale.number} - {lastSale.cashier_name}</span>
                      {lastSale.items.map((item) => (
                        <div key={item.id} className="totals"><div className="row"><span>{item.product_name} x {item.quantity_milli / 1000}</span><span>{money(item.line_total_minor)}</span></div></div>
                      ))}
                      <div className="totals">
                        <div className="row"><span>{t.discount}</span><span>{money(lastSale.discount_minor)}</span></div>
                        <div className="row grand"><span>{t.salesTotal}</span><span>{money(lastSale.total_minor)}</span></div>
                        {lastSale.payments.map((payment, index) => (
                          <div key={index} className="row"><span>{payment.kind}</span><span>{money(payment.amount_minor)} - {t.change}: {money(payment.change_minor)}</span></div>
                        ))}
                      </div>
                      {lastSale.receipt_footer ? <span className="caption">{lastSale.receipt_footer}</span> : null}
                    </div>
                  ) : null}
                </aside>
              </div>

              <section className="panel">
                <h2>{t.salesHistory}</h2>
                {sales.length === 0 ? (
                  <div className="empty"><strong>{t.noSalesYet}</strong></div>
                ) : (
                  <div className="table-wrap">
                    <table className="data">
                      <thead><tr><th>{t.receipt}</th><th>{t.status}</th><th>{t.cashier}</th><th className="num">{t.salesTotal}</th></tr></thead>
                      <tbody>
                        {sales.map((sale) => (
                          <tr key={sale.id}>
                            <td>{sale.number}</td>
                            <td><span className="badge ok">{sale.status}</span></td>
                            <td>{sale.cashier_name}</td>
                            <td className="num">{money(sale.total_minor)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>
            </div>
          ) : null}

          {view === "warehouse" && website ? (
            <div className="stack">
              {summary ? (
                <dl className="kpi-grid">
                  <div className="kpi"><dt>{t.inventoryValue}</dt><dd>{money(summary.total_value_minor)}</dd></div>
                  <div className="kpi"><dt>{t.lowStock}</dt><dd>{summary.low_stock_count}</dd></div>
                  <div className="kpi"><dt>{t.outOfStock}</dt><dd>{summary.out_of_stock_count}</dd></div>
                  <div className="kpi"><dt>{t.pendingPurchases}</dt><dd>{summary.pending_purchases}</dd></div>
                  <div className="kpi"><dt>{t.payable}</dt><dd>{money(summary.payable_minor)}</dd></div>
                </dl>
              ) : (
                <div className="empty"><strong>{t.loading}</strong>{t.warehouseDashboard}</div>
              )}
              <section className="panel">
                <h2>{t.stock}</h2>
                {stock.length === 0 ? (
                  <div className="empty"><strong>{t.noStockYet}</strong></div>
                ) : (
                  <div className="table-wrap"><table className="data">
                    <thead><tr><th>{t.item}</th><th>SKU</th><th className="num">{t.quantity}</th><th className="num">{t.inventoryValue}</th><th>{t.status}</th></tr></thead>
                    <tbody>
                      {stock.map((balance) => (
                        <tr key={`${balance.item_type}-${balance.item_id}`}>
                          <td>{balance.item_name}</td><td>{balance.sku}</td>
                          <td className="num">{balance.quantity_milli / 1000}</td>
                          <td className="num">{money(balance.value_minor)}</td>
                          <td>{balance.quantity_milli <= 0 ? <span className="badge danger">{t.outOfStockLabel}</span> : balance.low_stock ? <span className="badge warn">{t.lowStock}</span> : <span className="badge ok">{t.available}</span>}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table></div>
                )}
              </section>
              <div className="grid-2">
                <section className="panel">
                  <h2>{t.purchases}</h2>
                  {purchases.length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.purchases}</div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.receipt}</th><th>{t.supplier}</th><th>{t.status}</th><th className="num">{t.payable}</th><th>{t.actions}</th></tr></thead>
                      <tbody>
                        {purchases.map((purchase) => (
                          <tr key={purchase.id}>
                            <td>{purchase.number}</td><td>{purchase.supplier_name}</td>
                            <td><span className="badge">{purchase.status}</span></td>
                            <td className="num">{money(purchase.payable_minor)}</td>
                            <td><div className="button-row">
                              {purchase.status === "ordered" || purchase.status === "partially_received" ? (
                                <button className="button secondary" type="button" onClick={() => onReceiveRemaining(purchase)}>{t.receiveRemaining}</button>
                              ) : null}
                              {purchase.payable_minor > 0 ? (
                                <button className="button ghost" type="button" onClick={() => onPayPayable(purchase)}>{t.payPayable}</button>
                              ) : null}
                            </div></td>
                          </tr>
                        ))}
                      </tbody>
                    </table></div>
                  )}
                </section>
                <section className="panel">
                  <h2>{t.createPurchase}</h2>
                  <form onSubmit={onCreatePurchase} className="form">
                    <div className="field">
                      <label htmlFor="purchase-supplier">{t.supplier}</label>
                      <select id="purchase-supplier" value={newPurchase.supplierId} onChange={(event) => setNewPurchase({ ...newPurchase, supplierId: event.target.value })} required>
                        <option value="" />
                        {suppliers.map((supplier) => (<option key={supplier.id} value={supplier.id}>{supplier.name}</option>))}
                      </select>
                    </div>
                    <div className="field">
                      <label htmlFor="purchase-item">{t.item}</label>
                      <select id="purchase-item" value={newPurchase.itemKey} onChange={(event) => setNewPurchase({ ...newPurchase, itemKey: event.target.value })} required>
                        <option value="" />
                        {catalog.map((item) => (<option key={`${item.itemType}-${item.id}`} value={`${item.itemType}|${item.id}`}>{item.name}</option>))}
                      </select>
                    </div>
                    <div className="form-grid">
                      <div className="field">
                        <label htmlFor="purchase-quantity">{t.quantity}</label>
                        <input id="purchase-quantity" type="number" min="0.001" step="0.001" value={newPurchase.quantity} onChange={(event) => setNewPurchase({ ...newPurchase, quantity: event.target.value })} required />
                      </div>
                      <div className="field">
                        <label htmlFor="purchase-unit-cost">{t.unitCost}</label>
                        <input id="purchase-unit-cost" type="number" min="0" value={rupiahInput(newPurchase.unitCost)} onChange={(event) => setNewPurchase({ ...newPurchase, unitCost: toMinor(event.target.value) })} required />
                      </div>
                    </div>
                    <button className="button" type="submit">{t.createPurchase}</button>
                  </form>
                </section>
              </div>
            </div>
          ) : null}

          {view === "recipes" && website ? (
            <section className="panel">
              {recipes.length === 0 ? (
                <div className="empty"><strong>{t.noRecipesYet}</strong></div>
              ) : (
                <div className="table-wrap"><table className="data">
                  <thead><tr><th>{t.product}</th><th>{t.status}</th><th className="num">HPP</th><th className="num">{t.margin}</th><th>{t.actions}</th></tr></thead>
                  <tbody>
                    {recipes.map((recipe) => (
                      <tr key={recipe.id}>
                        <td>{recipe.product_name} <span className="caption">v{recipe.version}</span></td>
                        <td><span className={recipe.status === "active" ? "badge ok" : "badge"}>{recipe.status}</span></td>
                        <td className="num">{money(recipe.unit_cost_minor)}</td>
                        <td className="num">{money(recipe.margin_minor)}</td>
                        <td>{recipe.status !== "active" ? (
                          <button className="button secondary" type="button" onClick={async () => { await activateRecipe(website.id, recipe.id, accessToken); await reloadProduction(); }}>{t.activate}</button>
                        ) : null}</td>
                      </tr>
                    ))}
                  </tbody>
                </table></div>
              )}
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
                  <input id="recipe-additional" type="number" min="0" value={rupiahInput(recipeForm.additionalCost)} onChange={(event) => setRecipeForm({ ...recipeForm, additionalCost: toMinor(event.target.value) })} />
                </div>
                <label className="check-field">
                  <input type="checkbox" checked={recipeForm.deductOnSale} onChange={(event) => setRecipeForm({ ...recipeForm, deductOnSale: event.target.checked })} />
                  {t.deductOnSale}
                </label>
                <button className="button" type="submit">{t.createRecipe}</button>
              </form>
              <h3 style={{ marginTop: 24 }}>{t.production}</h3>
              {productions.length === 0 ? (
                <div className="empty"><strong>{t.noDataYet}</strong>{t.production}</div>
              ) : (
                <div className="table-wrap"><table className="data">
                  <thead><tr><th>{t.product}</th><th className="num">{t.actualYield}</th><th className="num">{t.waste}</th><th className="num">HPP</th></tr></thead>
                  <tbody>
                    {productions.map((production) => (
                      <tr key={production.id}><td>{production.product_name}</td><td className="num">{production.actual_yield_milli / 1000}</td><td className="num">{production.waste_milli / 1000}</td><td className="num">{money(production.unit_cost_minor)}</td></tr>
                    ))}
                  </tbody>
                </table></div>
              )}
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
              <button className="button secondary" type="button" onClick={onCreateOpname}>{t.createOpname}</button>
              {opnameSessions.map((session) => (
                <div key={session.id} className="panel">
                  <p><span className="badge">{session.status}</span> {t.variance}: {money(session.variance_value_minor)}</p>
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
                      <button className="button secondary" type="button" onClick={() => onTransitionOpname(session, "submit")}>{t.submit}</button>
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
            <section className="panel">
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
                  className="button secondary"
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
                <dl className="kpi-grid">
                  <div className="kpi"><dt>{t.netRevenue}</dt><dd>{money(dashboard.sales.net_revenue_minor)}</dd></div>
                  <div className="kpi"><dt>{t.grossProfit}</dt><dd>{money(dashboard.sales.gross_profit_minor)}</dd></div>
                  <div className="kpi"><dt>{t.operatingExpenses}</dt><dd>{money(dashboard.profit_loss.operating_expense_minor)}</dd></div>
                  <div className="kpi"><dt>{t.netProfit}</dt><dd>{money(dashboard.profit_loss.net_profit_minor)}</dd></div>
                  <div className="kpi"><dt>{t.cashBalance}</dt><dd>{money(dashboard.cash_balance_minor)}</dd></div>
                  <div className="kpi"><dt>{t.receivablesPayables}</dt><dd>{money(dashboard.receivables_minor)} / {money(dashboard.payables_minor)}</dd></div>
                  <div className="kpi"><dt>{t.stock}</dt><dd>{money(dashboard.inventory_value_minor)}</dd></div>
                  <div className="kpi"><dt>{t.shift}</dt><dd>{dashboard.open_shifts}</dd></div>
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
                  <input id="expense-amount" type="number" min="1" value={rupiahInput(expenseForm.amount)} onChange={(event) => setExpenseForm({ ...expenseForm, amount: toMinor(event.target.value) })} required />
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
                    {receivable.customer_name} - {t.remaining}: {money(receivable.remaining_minor)} - {receivable.status}
                    {receivable.due_date ? ` - ${t.dueDate}: ${receivable.due_date}` : ""}
                    {receivable.remaining_minor > 0 ? (
                      <>
                        <input
                          type="number"
                          min="1"
                          aria-label={`${t.pay} ${receivable.customer_name}`}
                          value={rupiahInput(receivablePay[receivable.id] ?? "0")}
                          onChange={(event) => setReceivablePay({ ...receivablePay, [receivable.id]: toMinor(event.target.value) })}
                        />
                        <button className="button secondary" type="button" onClick={() => onPayReceivable(receivable)}>{t.pay}</button>
                      </>
                    ) : null}
                  </li>
                ))}
                {payables.map((payable) => (
                  <li key={payable.purchase_id}>{payable.supplier_name} ({payable.number}) - {t.remaining}: {money(payable.remaining_minor)}</li>
                ))}
              </ul>
            </section>
          ) : null}

          {view === "sync" && website ? (
            <div className="stack">
              <dl className="kpi-grid">
                <div className="kpi"><dt>{t.connection}</dt><dd>{online ? t.onlineLabel : t.offlineLabel}</dd></div>
                <div className="kpi"><dt>{t.queuedOperations}</dt><dd>{offlineQueue.length}</dd></div>
                <div className="kpi"><dt>{t.conflicts}</dt><dd>{syncInfo?.counts.conflict ?? 0}</dd></div>
                <div className="kpi"><dt>{t.devices}</dt><dd>{syncInfo?.devices.length ?? 0}</dd></div>
              </dl>
              <section className="panel">
                <div className="shift-bar" style={{ marginBottom: 0 }}>
                  <p>{offlineQueue.length === 0 && (syncInfo?.counts.conflict ?? 0) === 0 ? t.allSynced : `${t.queuedOperations}: ${offlineQueue.length}`}</p>
                  <button className="button" type="button" onClick={onSyncNow}>{t.syncNow}</button>
                </div>
              </section>
              <div className="grid-2">
                <section className="panel">
                  <h2>{t.queuedOperations}</h2>
                  {offlineQueue.length === 0 ? (
                    <div className="empty"><strong>{t.allSynced}</strong></div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.item}</th><th>ID</th></tr></thead>
                      <tbody>{offlineQueue.map((operation) => (
                        <tr key={operation.client_operation_id}><td>{operation.type}</td><td className="caption">{operation.client_operation_id}</td></tr>
                      ))}</tbody>
                    </table></div>
                  )}
                  <h2 style={{ marginTop: 24 }}>{t.conflicts}</h2>
                  {(syncInfo?.conflicts ?? []).length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.conflicts}</div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.item}</th><th>{t.reason}</th><th>{t.actions}</th></tr></thead>
                      <tbody>{(syncInfo?.conflicts ?? []).map((operation) => (
                        <tr key={operation.id}>
                          <td>{operation.type}</td>
                          <td><span className="badge warn">{operation.reason}</span></td>
                          <td><div className="button-row">
                            <button className="button secondary" type="button" onClick={async () => { await resolveSyncOperation(website.id, operation.id, "retry", accessToken); await reloadSync(); }}>{t.retry}</button>
                            <button className="button danger" type="button" onClick={async () => { await resolveSyncOperation(website.id, operation.id, "discard", accessToken); await reloadSync(); }}>{t.discard}</button>
                          </div></td>
                        </tr>
                      ))}</tbody>
                    </table></div>
                  )}
                </section>
                <section className="panel">
                  <h2>{t.devices}</h2>
                  {(syncInfo?.devices ?? []).length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.devices}</div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.name}</th><th>{t.lastSync}</th><th>{t.actions}</th></tr></thead>
                      <tbody>{(syncInfo?.devices ?? []).map((device) => (
                        <tr key={device.id}>
                          <td>{device.name} <span className="caption">({device.platform})</span></td>
                          <td>{device.last_seen_at}</td>
                          <td>{device.revoked_at ? <span className="badge danger">{t.discard}</span> : (
                            <button className="button danger" type="button" onClick={async () => { await revokeDevice(website.id, device.id, accessToken); await reloadSync(); }}>{t.discard}</button>
                          )}</td>
                        </tr>
                      ))}</tbody>
                    </table></div>
                  )}
                </section>
              </div>
            </div>
          ) : null}

          {view === "brand" && website ? (
            <section className="panel">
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
                <label className="check-field">
                  <input type="checkbox" checked={websiteForm.copyMasterData} onChange={(event) => setWebsiteForm({ ...websiteForm, copyMasterData: event.target.checked })} /> {t.copyMasterData}
                </label>
                <div className="button-row">
                <button className="button" type="submit">{t.createWebsite}</button>
                <button
                  className="button secondary"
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
                </div>
              </form>
              <div className="button-row" style={{ marginTop: 18 }}>
                <button
                  className="button secondary"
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
                <label className="button secondary">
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
                  className="button danger"
                  type="button"
                  onClick={async () => {
                    await setWebsiteArchived(website.id, website.active !== false, accessToken);
                    await refreshWebsites();
                  }}
                >
                  {website.active === false ? t.unarchiveWebsite : t.archiveWebsite}
                </button>
                <button
                  className="button secondary"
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
                      {item.name} ({item.slug}) - {item.transactions} - {money(item.net_revenue_minor)} - {money(item.net_profit_minor)}
                    </li>
                  ))}
                  <li>{t.consolidated}: {consolidated.totals.transactions} - {money(consolidated.totals.net_revenue_minor)} - {money(consolidated.totals.net_profit_minor)}</li>
                </ul>
              ) : null}
            </section>
          ) : null}
          {view === "brand" && website && brand ? (
            <div className="grid-2" style={{ marginTop: 22 }}>
            <section className="panel">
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
                <div className="button-row">
                  <button className="button" type="submit">{t.save}</button>
                </div>
              </form>
            </section>
            <section className="panel brand-preview">
              <h2>{t.brandPreview}</h2>
              <div className="preview-head">
                <span className="brand-mark" style={{ background: brand.accent_color }}>{brand.initials}</span>
                <div>
                  <div className="brand-name">{brand.name}</div>
                  <div className="brand-domain">{brand.tagline}</div>
                </div>
              </div>
              <div className="receipt">
                <strong>{brand.receipt_header || brand.name}</strong>
                <span className="caption">{website.name}</span>
                <div className="totals">
                  <div className="row grand"><span>{t.salesTotal}</span><span>{money(1000000)}</span></div>
                </div>
                {brand.receipt_footer ? <span className="caption">{brand.receipt_footer}</span> : null}
              </div>
            </section>
            </div>
          ) : null}

          {view === "settings" && website && settings ? (
            <div className="grid-2">
              <section className="panel">
                  <form onSubmit={onSaveSettings} className="form">
                  <label className="check-field">
                    <input type="checkbox" checked={settings.tax_enabled} onChange={(event) => setSettings({ ...settings, tax_enabled: event.target.checked })} />
                    {t.taxEnabled}
                  </label>
                  <div className="field">
                    <label htmlFor="tax-rate">{t.taxRate}</label>
                    <input id="tax-rate" type="number" min={0} max={100} step="0.01" disabled={!settings.tax_enabled} value={settings.tax_rate_bps / 100} onChange={(event) => setSettings({ ...settings, tax_rate_bps: Math.round(Number(event.target.value) * 100) })} />
                  </div>
                  <label className="check-field">
                    <input type="checkbox" checked={settings.allow_negative_stock} onChange={(event) => setSettings({ ...settings, allow_negative_stock: event.target.checked })} />
                    {t.allowNegativeStock}
                  </label>
                  <label className="check-field">
                    <input type="checkbox" checked={settings.require_shift} onChange={(event) => setSettings({ ...settings, require_shift: event.target.checked })} />
                    {t.requireShift}
                  </label>
                  <div className="field">
                    <label htmlFor="low-stock">{t.lowStockThreshold}</label>
                    <input id="low-stock" type="number" min={0} value={settings.low_stock_threshold} onChange={(event) => setSettings({ ...settings, low_stock_threshold: Number(event.target.value) })} />
                  </div>
                  <div className="button-row">
                    <button className="button" type="submit">{t.save}</button>
                  </div>
                </form>
              </section>
              <section className="panel">
                <h2>{t.paymentMethods}</h2>
                {payments.length === 0 ? (
                  <div className="empty"><strong>{t.noDataYet}</strong>{t.paymentMethods}</div>
                ) : (
                  <div className="table-wrap"><table className="data">
                    <thead><tr><th>{t.name}</th><th>{t.status}</th></tr></thead>
                    <tbody>{payments.map((method) => (
                      <tr key={method.id}><td>{method.name}</td><td>{method.active ? <span className="badge ok">{t.active}</span> : <span className="badge">{t.discard}</span>}</td></tr>
                    ))}</tbody>
                  </table></div>
                )}
                <h3 style={{ marginTop: 24 }}>{t.addPaymentMethod}</h3>
                <form onSubmit={onAddPayment} className="form">
                  <div className="form-grid">
                    <div className="field">
                      <label htmlFor="payment-name">{t.name}</label>
                      <input id="payment-name" value={newPayment.name} onChange={(event) => setNewPayment({ ...newPayment, name: event.target.value })} required />
                    </div>
                    <div className="field">
                      <label htmlFor="payment-kind">{t.paymentMethods}</label>
                      <select id="payment-kind" value={newPayment.kind} onChange={(event) => setNewPayment({ ...newPayment, kind: event.target.value })}>
                        <option value="cash">Cash</option>
                        <option value="card">Card</option>
                        <option value="transfer">Transfer</option>
                        <option value="ewallet">E-wallet</option>
                        <option value="qris">QRIS</option>
                        <option value="other">Other</option>
                      </select>
                    </div>
                  </div>
                  <div className="button-row">
                    <button className="button secondary" type="submit">{t.addPaymentMethod}</button>
                  </div>
                </form>
              </section>
            </div>
          ) : null}

          {view === "users" && website ? (
            <div className="grid-wide">
              <section className="panel">
                  {usersForbidden ? <div className="empty"><strong>{t.ownerOnly}</strong></div> : null}
                {!usersForbidden && users.length === 0 ? (
                  <div className="empty"><strong>{t.noDataYet}</strong>{t.users}</div>
                ) : null}
                {users.length > 0 ? (
                  <div className="table-wrap"><table className="data">
                    <thead><tr><th>{t.name}</th><th>{t.email}</th><th>{t.role}</th><th>{t.status}</th></tr></thead>
                    <tbody>{users.map((user) => (
                      <tr key={user.id}>
                        <td>{user.name}</td><td>{user.email}</td>
                        <td><span className="badge">{user.role === "owner" ? t.owner : user.role === "warehouse_admin" ? t.warehouseAdmin : t.cashier}</span></td>
                        <td>{user.active ? <span className="badge ok">{t.active}</span> : <span className="badge danger">{t.discard}</span>}</td>
                      </tr>
                    ))}</tbody>
                  </table></div>
                ) : null}
              </section>
              {!usersForbidden ? (
                <section className="panel">
                  <h2>{t.addUserTitle}</h2>
                  <form onSubmit={onAddUser} className="form">
                    <div className="field">
                      <label htmlFor="new-user-name">{t.name}</label>
                      <input id="new-user-name" value={newUser.name} onChange={(event) => setNewUser({ ...newUser, name: event.target.value })} required />
                    </div>
                    <div className="field">
                      <label htmlFor="new-user-email">{t.email}</label>
                      <input id="new-user-email" type="email" value={newUser.email} onChange={(event) => setNewUser({ ...newUser, email: event.target.value })} required />
                    </div>
                    <div className="form-grid">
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
                    </div>
                    <div className="button-row">
                      <button className="button" type="submit">{t.addUser}</button>
                    </div>
                  </form>
                </section>
              ) : null}
            </div>
          ) : null}

          {view === "master" ? (
            <div className="stack">
              <div className="page-grid">
                {resources.map((resource) => (
                  <article key={resource} className="card page-card">
                    <h3>{labels[resource]}</h3>
                    <div className="page-card-meta">
                      <span className="muted">{t.masterData}</span>
                      <strong>{counts[resource] ?? 0}</strong>
                    </div>
                  </article>
                ))}
              </div>
              <div className="grid-2">
                <section className="panel">
                  <h2>{t.products}</h2>
                  {catalogItems.length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.products}</div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.product}</th><th>SKU</th><th className="num">{t.price}</th><th className="num">{t.available}</th></tr></thead>
                      <tbody>{catalogItems.map((item) => (
                        <tr key={item.product_id}><td>{item.name}</td><td>{item.sku}</td><td className="num">{money(item.price_minor)}</td><td className="num">{item.track_stock ? item.available_milli / 1000 : "-"}</td></tr>
                      ))}</tbody>
                    </table></div>
                  )}
                </section>
                <section className="panel">
                  <h2>{t.rawMaterials}</h2>
                  {catalog.filter((item) => item.itemType === "raw_material").length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.rawMaterials}</div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.item}</th></tr></thead>
                      <tbody>{catalog.filter((item) => item.itemType === "raw_material").map((item) => (
                        <tr key={item.id}><td>{item.name}</td></tr>
                      ))}</tbody>
                    </table></div>
                  )}
                  <h2 style={{ marginTop: 24 }}>{t.suppliers}</h2>
                  {suppliers.length === 0 ? (
                    <div className="empty"><strong>{t.noDataYet}</strong>{t.suppliers}</div>
                  ) : (
                    <div className="table-wrap"><table className="data">
                      <thead><tr><th>{t.supplier}</th></tr></thead>
                      <tbody>{suppliers.map((supplier) => (
                        <tr key={supplier.id}><td>{supplier.name}</td></tr>
                      ))}</tbody>
                    </table></div>
                  )}
                </section>
              </div>
            </div>
          ) : null}
        </main>

        <footer className="footer">
          <span>{brand?.name ?? preset.name}</span>
          <span>{website?.name ?? ""}</span>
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
