const apiBaseUrl = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export type Website = {
  active?: boolean;
  id: string;
  name: string;
  slug: string;
  currency: string;
  timezone: string;
  locale: "en" | "id";
};

export type Brand = {
  website_id: string;
  name: string;
  initials: string;
  tagline: string;
  accent_color: string;
  address: string;
  phone: string;
  email: string;
  receipt_header: string;
  receipt_footer: string;
};

export type WebsiteSettings = {
  website_id: string;
  tax_enabled: boolean;
  tax_rate_bps: number;
  service_charge_enabled: boolean;
  service_charge_bps: number;
  rounding_minor: number;
  allow_negative_stock: boolean;
  low_stock_threshold: number;
  require_shift: boolean;
  transaction_number_format: string;
  receipt_copies: number;
};

export type WebsiteUser = {
  id: string;
  name: string;
  email: string;
  phone: string;
  locale: "en" | "id";
  role: "owner" | "warehouse_admin" | "cashier";
  active: boolean;
};

export type PaymentMethod = {
  id: string;
  website_id: string;
  name: string;
  kind: string;
  active: boolean;
};

export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${apiBaseUrl}${path}`, {
    ...init,
    // The refresh token lives in an httpOnly cookie, so requests carry
    // credentials and identify as the web client. JavaScript never reads
    // or stores the refresh token.
    credentials: "include",
    headers: { "Content-Type": "application/json", "X-MyPOS-Client": "web", ...init.headers },
  });
  const payload = (response.status === 204 ? {} : await response.json()) as T & {
    error?: { code: string; message: string };
  };
  if (!response.ok) {
    throw new ApiError(payload.error?.code ?? "request_failed", payload.error?.message ?? "Request failed");
  }
  return payload;
}

export type Session = {
  access_token: string;
  access_expires_at: string;
  refresh_expires_at: string;
  session_id: string;
  user: { id: string; name: string; email: string; phone: string; locale: "en" | "id" };
  websites: Website[];
};

export function login(email: string, password: string) {
  return request<Session>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

// Refresh uses the httpOnly cookie. The Web Locks API serializes refresh
// across tabs so two tabs do not rotate the same token and trip the
// server-side reuse detection.
export function refreshSession() {
  const run = () => request<Session>("/api/v1/auth/refresh", { method: "POST" });
  if (typeof navigator !== "undefined" && "locks" in navigator) {
    return navigator.locks.request("mypos-refresh", run);
  }
  return run();
}

export function logout(accessToken: string) {
  return request<Record<string, never>>("/api/v1/auth/logout", {
    method: "POST",
    headers: { Authorization: `Bearer ${accessToken}` },
  });
}

export function getBrand(websiteId: string, accessToken: string) {
  return request<Brand>(`/api/v1/websites/${websiteId}/brand`, {
    headers: { Authorization: `Bearer ${accessToken}` },
  });
}

export function listMasterData(websiteId: string, resource: string, accessToken: string) {
  return request<{ data: Array<{ id: string; name: string }> }>(
    `/api/v1/websites/${websiteId}/${resource}`,
    { headers: { Authorization: `Bearer ${accessToken}` } },
  );
}

function authHeaders(accessToken: string) {
  return { Authorization: `Bearer ${accessToken}` };
}

export function updateBrand(websiteId: string, brand: Brand, accessToken: string) {
  return request<Brand>(`/api/v1/websites/${websiteId}/brand`, {
    method: "PUT",
    headers: authHeaders(accessToken),
    body: JSON.stringify(brand),
  });
}

export function getSettings(websiteId: string, accessToken: string) {
  return request<WebsiteSettings>(`/api/v1/websites/${websiteId}/settings`, {
    headers: authHeaders(accessToken),
  });
}

export function updateSettings(websiteId: string, settings: Partial<WebsiteSettings>, accessToken: string) {
  return request<WebsiteSettings>(`/api/v1/websites/${websiteId}/settings`, {
    method: "PATCH",
    headers: authHeaders(accessToken),
    body: JSON.stringify(settings),
  });
}

export function listWebsiteUsers(websiteId: string, accessToken: string) {
  return request<{ data: WebsiteUser[] }>(`/api/v1/websites/${websiteId}/users`, {
    headers: authHeaders(accessToken),
  });
}

export function createWebsiteUser(
  websiteId: string,
  user: { name: string; email: string; password: string; role: WebsiteUser["role"] },
  accessToken: string,
) {
  return request<WebsiteUser>(`/api/v1/websites/${websiteId}/users`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify(user),
  });
}

export function listPaymentMethods(websiteId: string, accessToken: string) {
  return request<{ data: PaymentMethod[] }>(`/api/v1/websites/${websiteId}/payment-methods`, {
    headers: authHeaders(accessToken),
  });
}

export function createPaymentMethod(websiteId: string, name: string, kind: string, accessToken: string) {
  return request<PaymentMethod>(`/api/v1/websites/${websiteId}/payment-methods`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ name, kind }),
  });
}

export type StockBalance = {
  item_type: string;
  item_id: string;
  item_name: string;
  sku: string;
  quantity_milli: number;
  average_cost_minor: number;
  value_minor: number;
  low_stock: boolean;
};

export type InventorySummary = {
  total_value_minor: number;
  low_stock_count: number;
  out_of_stock_count: number;
  pending_purchases: number;
  payable_minor: number;
};

export type Purchase = {
  id: string;
  supplier_id: string;
  supplier_name: string;
  number: string;
  status: string;
  total_minor: number;
  received_value_minor: number;
  paid_minor: number;
  payable_minor: number;
  items: Array<{
    id: string;
    item_type: string;
    item_id: string;
    item_name: string;
    quantity_ordered_milli: number;
    quantity_received_milli: number;
    unit_cost_minor: number;
  }>;
};

export function getInventorySummary(websiteId: string, accessToken: string) {
  return request<InventorySummary>(`/api/v1/websites/${websiteId}/inventory/summary`, {
    headers: authHeaders(accessToken),
  });
}

export function listStock(websiteId: string, accessToken: string) {
  return request<{ data: StockBalance[] }>(`/api/v1/websites/${websiteId}/stock`, {
    headers: authHeaders(accessToken),
  });
}

export function listPurchases(websiteId: string, accessToken: string) {
  return request<{ data: Purchase[] }>(`/api/v1/websites/${websiteId}/purchases`, {
    headers: authHeaders(accessToken),
  });
}

export function createPurchase(
  websiteId: string,
  purchase: {
    supplier_id: string;
    items: Array<{ item_type: string; item_id: string; quantity_ordered_milli: number; unit_cost_minor: number }>;
  },
  accessToken: string,
) {
  return request<Purchase>(`/api/v1/websites/${websiteId}/purchases`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify(purchase),
  });
}

export function receivePurchase(
  websiteId: string,
  purchaseId: string,
  items: Array<{ purchase_item_id: string; quantity_milli: number }>,
  accessToken: string,
) {
  return request<{ purchase: Purchase }>(`/api/v1/websites/${websiteId}/purchases/${purchaseId}/receive`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ idempotency_key: crypto.randomUUID(), items }),
  });
}

export function payPurchase(websiteId: string, purchaseId: string, amountMinor: number, accessToken: string) {
  return request<{ purchase: Purchase }>(`/api/v1/websites/${websiteId}/purchases/${purchaseId}/payments`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ amount_minor: amountMinor }),
  });
}

export type CatalogItem = {
  product_id: string;
  sku: string;
  name: string;
  price_minor: number;
  track_stock: boolean;
  available_milli: number;
};

export type Shift = {
  id: string;
  status: string;
  opening_cash_minor: number;
  cash_sales_minor: number;
  non_cash_sales_minor: number;
  cash_refunds_minor: number;
  expected_cash_minor: number;
  variance_minor?: number;
};

export type Sale = {
  id: string;
  number: string;
  status: string;
  subtotal_minor: number;
  discount_minor: number;
  tax_minor: number;
  total_minor: number;
  brand_name: string;
  receipt_header: string;
  receipt_footer: string;
  cashier_name: string;
  created_at: string;
  items: Array<{
    id: string;
    product_name: string;
    quantity_milli: number;
    unit_price_minor: number;
    line_total_minor: number;
  }>;
  payments: Array<{ kind: string; amount_minor: number; tendered_minor: number; change_minor: number }>;
};

export function listCatalog(websiteId: string, accessToken: string) {
  return request<{ data: CatalogItem[] }>(`/api/v1/websites/${websiteId}/catalog`, {
    headers: authHeaders(accessToken),
  });
}

export function getCurrentShift(websiteId: string, accessToken: string) {
  return request<{ shift: Shift | null }>(`/api/v1/websites/${websiteId}/shifts/current`, {
    headers: authHeaders(accessToken),
  });
}

export function openShift(websiteId: string, openingCashMinor: number, accessToken: string) {
  return request<Shift>(`/api/v1/websites/${websiteId}/shifts`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ opening_cash_minor: openingCashMinor }),
  });
}

export function closeShift(websiteId: string, shiftId: string, countedCashMinor: number, note: string, accessToken: string) {
  return request<Shift>(`/api/v1/websites/${websiteId}/shifts/${shiftId}/close`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ counted_cash_minor: countedCashMinor, note }),
  });
}

export function checkout(
  websiteId: string,
  payload: {
    discount_minor: number;
    items: Array<{ product_id: string; quantity_milli: number }>;
    payments: Array<{ payment_method_id: string; amount_minor: number; tendered_minor: number }>;
  },
  accessToken: string,
) {
  return request<Sale>(`/api/v1/websites/${websiteId}/sales`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ idempotency_key: crypto.randomUUID(), ...payload }),
  });
}

export function listSales(websiteId: string, accessToken: string) {
  return request<{ data: Sale[] }>(`/api/v1/websites/${websiteId}/sales`, {
    headers: authHeaders(accessToken),
  });
}

export type Recipe = {
  id: string;
  product_id: string;
  product_name: string;
  version: number;
  status: string;
  yield_milli: number;
  deduct_on_sale: boolean;
  batch_cost_minor: number;
  unit_cost_minor: number;
  margin_minor: number;
  items: Array<{ raw_material_name: string; quantity_milli: number; line_cost_minor: number }>;
};

export type Production = {
  id: string;
  product_name: string;
  actual_yield_milli: number;
  waste_milli: number;
  unit_cost_minor: number;
};

export type OpnameSession = {
  id: string;
  status: string;
  variance_value_minor: number;
  items: Array<{
    id: string;
    item_name: string;
    system_quantity_milli: number;
    counted_quantity_milli?: number;
    variance_milli?: number;
  }>;
};

export function listRecipes(websiteId: string, accessToken: string) {
  return request<{ data: Recipe[] }>(`/api/v1/websites/${websiteId}/recipes`, {
    headers: authHeaders(accessToken),
  });
}

export function createRecipe(
  websiteId: string,
  payload: {
    product_id: string;
    yield_milli: number;
    additional_cost_minor: number;
    deduct_on_sale: boolean;
    activate: boolean;
    items: Array<{ raw_material_id: string; quantity_milli: number }>;
  },
  accessToken: string,
) {
  return request<Recipe>(`/api/v1/websites/${websiteId}/recipes`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify(payload),
  });
}

export function activateRecipe(websiteId: string, recipeId: string, accessToken: string) {
  return request<Recipe>(`/api/v1/websites/${websiteId}/recipes/${recipeId}/activate`, {
    method: "POST",
    headers: authHeaders(accessToken),
  });
}

export function listProductions(websiteId: string, accessToken: string) {
  return request<{ data: Production[] }>(`/api/v1/websites/${websiteId}/productions`, {
    headers: authHeaders(accessToken),
  });
}

export function runProduction(
  websiteId: string,
  payload: { recipe_id: string; batches_milli: number; actual_yield_milli: number; waste_milli: number },
  accessToken: string,
) {
  return request<Production>(`/api/v1/websites/${websiteId}/productions`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ idempotency_key: crypto.randomUUID(), ...payload }),
  });
}

export function recordWaste(
  websiteId: string,
  payload: { item_type: string; item_id: string; quantity_milli: number; reason: string },
  accessToken: string,
) {
  return request<{ value_minor: number }>(`/api/v1/websites/${websiteId}/waste`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify(payload),
  });
}

export function listOpname(websiteId: string, accessToken: string) {
  return request<{ data: OpnameSession[] }>(`/api/v1/websites/${websiteId}/opname`, {
    headers: authHeaders(accessToken),
  });
}

export function createOpname(websiteId: string, accessToken: string) {
  return request<OpnameSession>(`/api/v1/websites/${websiteId}/opname`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ note: "" }),
  });
}

export function countOpname(
  websiteId: string,
  sessionId: string,
  counts: Array<{ opname_item_id: string; counted_quantity_milli: number }>,
  accessToken: string,
) {
  return request<OpnameSession>(`/api/v1/websites/${websiteId}/opname/${sessionId}/counts`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ counts }),
  });
}

export function transitionOpname(websiteId: string, sessionId: string, action: string, accessToken: string) {
  return request<OpnameSession>(`/api/v1/websites/${websiteId}/opname/${sessionId}/${action}`, {
    method: "POST",
    headers: authHeaders(accessToken),
  });
}

export type OwnerDashboard = {
  sales: { transactions: number; net_revenue_minor: number; gross_profit_minor: number; average_basket_minor: number };
  profit_loss: { revenue_minor: number; operating_expense_minor: number; net_profit_minor: number };
  cash_balance_minor: number;
  receivables_minor: number;
  overdue_receivables: number;
  payables_minor: number;
  inventory_value_minor: number;
  low_stock_count: number;
  open_shifts: number;
};

export type Receivable = {
  id: string;
  customer_name: string;
  amount_minor: number;
  paid_minor: number;
  remaining_minor: number;
  due_date?: string;
  status: string;
};

export type Payable = {
  purchase_id: string;
  number: string;
  supplier_name: string;
  remaining_minor: number;
};

function reportQuery(from: string, to: string) {
  const params = new URLSearchParams();
  if (from) params.set("from", from);
  if (to) params.set("to", to);
  const query = params.toString();
  return query ? `?${query}` : "";
}

export function ownerDashboard(websiteId: string, from: string, to: string, accessToken: string) {
  return request<OwnerDashboard>(`/api/v1/websites/${websiteId}/reports/owner-dashboard${reportQuery(from, to)}`, {
    headers: authHeaders(accessToken),
  });
}

export function salesReportCsvUrl(websiteId: string, from: string, to: string) {
  return `${apiBaseUrl}/api/v1/websites/${websiteId}/reports/sales.csv${reportQuery(from, to)}`;
}

export function listReceivables(websiteId: string, accessToken: string) {
  return request<{ receivables: Receivable[]; payables: Payable[] }>(`/api/v1/websites/${websiteId}/receivables`, {
    headers: authHeaders(accessToken),
  });
}

export function payReceivable(websiteId: string, receivableId: string, amountMinor: number, accessToken: string) {
  return request<Receivable>(`/api/v1/websites/${websiteId}/receivables/${receivableId}/payments`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ amount_minor: amountMinor }),
  });
}

export function recordExpense(
  websiteId: string,
  payload: { category: string; amount_minor: number; note: string },
  accessToken: string,
) {
  return request<{ id: string }>(`/api/v1/websites/${websiteId}/expenses`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify(payload),
  });
}

export type Device = {
  id: string;
  name: string;
  platform: string;
  client_device_id: string;
  revoked_at?: string;
  last_seen_at: string;
};

export type SyncOperation = {
  id: string;
  client_operation_id: string;
  type: string;
  status: string;
  reason?: string;
  result_id?: string;
  created_at: string;
};

export type SyncStatus = {
  counts: Record<string, number>;
  devices: Device[];
  operations: SyncOperation[];
  conflicts: SyncOperation[];
};

export function registerDevice(websiteId: string, name: string, clientDeviceId: string, accessToken: string) {
  return request<Device>(`/api/v1/websites/${websiteId}/devices`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ name, platform: "web", client_device_id: clientDeviceId }),
  });
}

export function revokeDevice(websiteId: string, deviceId: string, accessToken: string) {
  return request<Device>(`/api/v1/websites/${websiteId}/devices/${deviceId}`, {
    method: "DELETE",
    headers: authHeaders(accessToken),
  });
}

export function syncBatch(
  websiteId: string,
  deviceId: string,
  operations: { client_operation_id: string; type: string; payload: unknown }[],
  accessToken: string,
) {
  return request<{ data: SyncOperation[] }>(`/api/v1/websites/${websiteId}/sync/batch`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ device_id: deviceId, operations }),
  });
}

export function syncStatus(websiteId: string, accessToken: string) {
  return request<SyncStatus>(`/api/v1/websites/${websiteId}/sync/status`, {
    headers: authHeaders(accessToken),
  });
}

export function resolveSyncOperation(websiteId: string, operationId: string, action: "retry" | "discard", accessToken: string) {
  return request<SyncOperation>(`/api/v1/websites/${websiteId}/sync/operations/${operationId}/resolve`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ action }),
  });
}

export function createWebsite(name: string, slug: string, accessToken: string) {
  return request<{ website: Website }>("/api/v1/websites", {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ name, slug }),
  });
}

export function duplicateWebsite(websiteId: string, name: string, slug: string, copyMasterData: boolean, accessToken: string) {
  return request<{ website: Website }>(`/api/v1/websites/${websiteId}/duplicate`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify({ name, slug, copy_master_data: copyMasterData }),
  });
}

export function setWebsiteArchived(websiteId: string, archived: boolean, accessToken: string) {
  return request<Website>(`/api/v1/websites/${websiteId}/${archived ? "archive" : "unarchive"}`, {
    method: "POST",
    headers: authHeaders(accessToken),
  });
}

export function exportConfig(websiteId: string, accessToken: string) {
  return request<unknown>(`/api/v1/websites/${websiteId}/config-export`, {
    headers: authHeaders(accessToken),
  });
}

export function importConfig(websiteId: string, config: unknown, accessToken: string) {
  return request<unknown>(`/api/v1/websites/${websiteId}/config-import`, {
    method: "POST",
    headers: authHeaders(accessToken),
    body: JSON.stringify(config),
  });
}

export type ConsolidatedReport = {
  websites: { website_id: string; name: string; slug: string; active: boolean; transactions: number; net_revenue_minor: number; net_profit_minor: number }[];
  totals: { transactions: number; net_revenue_minor: number; net_profit_minor: number };
};

export function consolidatedReport(accessToken: string) {
  return request<ConsolidatedReport>("/api/v1/reports/consolidated", {
    headers: authHeaders(accessToken),
  });
}
