import { Button } from "./Button";
import { useState, type ReactNode, type FormEvent } from "react";
import { QueryClient, useQuery } from "@tanstack/react-query";

export const cache = new QueryClient({ defaultOptions: { queries: { retry: false } } });
export type User = {
  ID: number;
  Name: string;
  Admin: boolean;
  Permissions: string[];
  Offices: number[];
};
export type Option = { id: number; name: string };
export async function api(path: string, body?: string, key?: string) {
  const response = await fetch(
    "/api/v1/" + path,
    body === undefined
      ? {}
      : {
          method: "POST",
          body,
          headers: {
            "Idempotency-Key": key ?? crypto.randomUUID(),
            "Content-Type": "application/json",
          },
        },
  );
  if (response.status === 401 && path !== "me") location.reload();
  if (!response.ok) throw new Error(await response.text());
  return response.json();
}
export function useData<T>(path: string, enabled = true) {
  return useQuery<T>({ queryKey: [path], queryFn: () => api(path), enabled });
}
export function useRows<T = Option>(path: string, enabled = true) {
  const { data, error } = useData<T[]>(path, enabled);
  if (error) throw error;
  return data ?? [];
}
type FormProps = {
  path: string;
  children: ReactNode;
  initial?: object;
  label?: string;
  done?: (id: number) => void;
};
export function Form({ path, children, initial, label = "Save", done }: FormProps) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [retry, setRetry] = useState({ body: "", key: "" });
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const form = event.currentTarget;
    const values: Record<string, unknown> = { ...initial };
    const data = new FormData(form);
    for (const field of form.elements) {
      if (
        !(
          field instanceof HTMLInputElement ||
          field instanceof HTMLSelectElement ||
          field instanceof HTMLTextAreaElement
        ) ||
        !field.name
      )
        continue;
      const name = field.name;
      if (field.dataset.list)
        values[name] = data
          .getAll(name)
          .map((v) => (field.dataset.list === "number" ? Number(v) : v));
      else if (field.type === "checkbox") values[name] = (field as HTMLInputElement).checked;
      else if (field.type === "number" || field.dataset.number)
        values[name] = field.value === "" ? null : Number(field.value);
      else
        values[name] =
          field.value === "" && (field.type === "date" || field.dataset.nullable)
            ? null
            : field.value;
    }
    const body = JSON.stringify(values);
    const key = retry.body === body ? retry.key : crypto.randomUUID();
    setRetry({ body, key });
    setBusy(true);
    setMessage("");
    try {
      const id = await api(path, body, key);
      setRetry({ body: "", key: "" });
      form.reset();
      setMessage("Saved");
      await cache.invalidateQueries();
      done?.(id);
    } catch (error) {
      setMessage((error as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <form onSubmit={submit}>
      {children}
      <footer>
        <Button disabled={busy}>{busy ? "Saving…" : label}</Button>
        <span role="status">{message}</span>
      </footer>
    </form>
  );
}
export function Pick({
  name,
  label,
  options,
  value,
  optional = false,
}: {
  name: string;
  label: string;
  options: Option[];
  value?: number;
  optional?: boolean;
}) {
  return (
    <label>
      {label}
      <select name={name} data-number="yes" defaultValue={value ?? ""} required={!optional}>
        <option value="">Choose…</option>
        {options.map((o) => (
          <option key={o.id} value={o.id}>
            {o.name}
          </option>
        ))}
      </select>
    </label>
  );
}
export function Choice({
  name,
  label,
  options,
  value,
}: {
  name: string;
  label: string;
  options: string[];
  value?: string;
}) {
  return (
    <label>
      {label}
      <select name={name} defaultValue={value}>
        {options.map((o) => (
          <option key={o}>{o}</option>
        ))}
      </select>
    </label>
  );
}
export function Checks({
  name,
  options,
  values = [],
}: {
  name: string;
  options: Option[];
  values?: number[];
}) {
  return (
    <fieldset>
      <legend>{name}</legend>
      {options.map((o) => (
        <label key={o.id}>
          <input
            type="checkbox"
            name={name}
            data-list="number"
            value={o.id}
            defaultChecked={values.includes(o.id)}
          />
          {o.name}
        </label>
      ))}
    </fieldset>
  );
}
