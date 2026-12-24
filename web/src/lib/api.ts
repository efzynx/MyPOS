const apiBaseUrl = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export type Website = {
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
  receipt_header: string;
  receipt_footer: string;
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
    headers: { "Content-Type": "application/json", ...init.headers },
  });
  const payload = (await response.json()) as T & {
    error?: { code: string; message: string };
  };
  if (!response.ok) {
    throw new ApiError(payload.error?.code ?? "request_failed", payload.error?.message ?? "Request failed");
  }
  return payload;
}

export function login(email: string, password: string) {
  return request<{ access_token: string; refresh_token: string; session_id: string; websites: Website[] }>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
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
