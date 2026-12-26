import { QueryClient, useQuery } from "@tanstack/react-query";

export interface EmployeeAccess {
  ID: number;
  Name: string;
  Admin: boolean;
  Permissions: string[];
  Offices: number[];
}

export const cache = new QueryClient({ defaultOptions: { queries: { retry: false } } });

export function allowed(user: EmployeeAccess, permission: string) {
  return user.Admin || user.Permissions.includes(permission);
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch("/api/v1/" + path, init);
  if (response.status === 401 && path !== "me") location.reload();
  if (!response.ok) throw new Error(await response.text());
  return (await response.json()) as T;
}

export function useRows<T>(path: string, enabled = true) {
  const { data, error } = useQuery({
    queryKey: [path],
    queryFn: () => request<T[]>(path),
    enabled,
  });
  if (error) throw error;
  return data ?? [];
}

export function post(path: string, body: object, key = crypto.randomUUID()) {
  return request<number>(path, {
    method: "POST",
    headers: { "Idempotency-Key": key, "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
