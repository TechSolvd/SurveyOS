import { useState, type ReactNode, type FormEvent } from "react";
import { cache, post } from "../api";
import { Button } from "./Button";

interface Props {
  path: string;
  label: string;
  children?: ReactNode;
  values: (form: FormData) => object;
  saved?: (id: number) => void;
}

// A network failure can happen after the server commits. Keep the retry
// key until the same submission succeeds or the employee changes the form.
export function Form({ path, label, children, values, saved }: Props) {
  const [last, setLast] = useState<{ body: string; key: ReturnType<typeof crypto.randomUUID> }>();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const form = event.currentTarget;
    const payload = values(new FormData(form));
    const body = JSON.stringify([path, payload]);
    const key = body === last?.body ? last.key : crypto.randomUUID();
    setLast({ body, key });
    setBusy(true);
    setMessage("");
    try {
      const id = await post(path, payload, key);
      setLast(undefined);
      form.reset();
      await cache.invalidateQueries();
      setMessage("Saved");
      saved?.(id);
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
  optional,
}: {
  name: string;
  label: string;
  options: { id: number; name: string }[];
  value?: number;
  optional?: boolean;
}) {
  return (
    <label>
      {label}
      <select name={name} defaultValue={value ?? ""} required={!optional}>
        <option value="">Choose…</option>
        {options.map((v) => (
          <option key={v.id} value={v.id}>
            {v.name}
          </option>
        ))}
      </select>
    </label>
  );
}
