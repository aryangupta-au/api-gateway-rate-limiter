import type { ApiKeyRecord, PolicyRecord, UsageResponse } from "./types";

const ADMIN_TOKEN_KEY = "gateway-admin-token";

export function getAdminToken(): string {
  return sessionStorage.getItem(ADMIN_TOKEN_KEY) ?? "";
}

export function setAdminToken(token: string): void {
  if (token) sessionStorage.setItem(ADMIN_TOKEN_KEY, token);
  else sessionStorage.removeItem(ADMIN_TOKEN_KEY);
}

async function request<T>(path: string): Promise<T> {
  const response = await fetch(path, {
    headers: { "X-Admin-Token": getAdminToken() },
  });
  if (!response.ok) {
    throw new Error(`Gateway returned ${response.status} for ${path}`);
  }
  return (await response.json()) as T;
}

export function fetchUsage(): Promise<UsageResponse> {
  return request<UsageResponse>("/admin/usage?limit=25");
}

export async function fetchKeys(): Promise<ApiKeyRecord[]> {
  const data = await request<{ keys: ApiKeyRecord[] }>("/admin/keys");
  return data.keys;
}

export async function fetchPolicies(): Promise<PolicyRecord[]> {
  const data = await request<{ policies: PolicyRecord[] }>("/admin/policies");
  return data.policies;
}

export async function fetchHealth(): Promise<{ status: string }> {
  const response = await fetch("/healthz");
  if (!response.ok) throw new Error(`Health check returned ${response.status}`);
  return (await response.json()) as { status: string };
}
