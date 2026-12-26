import { useState, type FormEvent } from "react";
import { api, cache, Form, useRows, type User } from "./ui";
import type { ResearchData } from "./Research";
type Provider = {
  id: number;
  endpoint: string;
  bucket: string;
  region: string;
  active: boolean;
  revision: number;
};
type Document = {
  id: number;
  category: string;
  name: string;
  version: number;
  verified: boolean;
  source: number;
  proposal: number;
  visible: boolean;
};
export function Storage() {
  const providers = useRows<Provider>("storage");
  const [id, select] = useState(0);
  const v = providers.find((p) => p.id === id);
  return (
    <>
      <h2>Private S3 storage</h2>
      <nav>
        <button onClick={() => select(0)}>New provider</button>
        {providers.map((p) => (
          <button key={p.id} onClick={() => select(p.id)}>
            {p.bucket}
            {p.active ? " (active)" : ""}
          </button>
        ))}
      </nav>
      <Form
        path="storage"
        initial={v}
        key={id + "-" + v?.revision}
        label="Validate and save"
        done={select}
      >
        <label>
          HTTPS host
          <input name="endpoint" required readOnly={!!v} defaultValue={v?.endpoint} />
        </label>
        <label>
          Bucket
          <input name="bucket" required readOnly={!!v} defaultValue={v?.bucket} />
        </label>
        <label>
          Region
          <input name="region" defaultValue={v?.region} readOnly={!!v} />
        </label>
        <label>
          Access key
          <input name="access" type="password" required autoComplete="off" />
        </label>
        <label>
          Secret key
          <input name="secret" type="password" required autoComplete="new-password" />
        </label>
        <label>
          <input name="active" type="checkbox" defaultChecked={v?.active} disabled={v?.active} />
          Use for new uploads
        </label>
      </Form>
    </>
  );
}
export function Documents({
  path,
  user,
  billingOnly = false,
}: {
  path: string;
  user: User;
  billingOnly?: boolean;
}) {
  const files = useRows<Document>(path + "documents");
  const [research] = useRows<ResearchData>(path + "research", !billingOnly);
  const proposals = useRows<{ number: string; id: number }>(path + "proposals", !billingOnly);
  const categories = billingOnly ? ["Billing"] : ["Project", "Research", "Proposal", "Deliverable"];
  const [kind, choose] = useState(categories[0]);
  const [status, message] = useState("");
  const [busy, setBusy] = useState(false);
  async function upload(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const data = new FormData(form);
    const file = data.get("file") as File;
    const params = new URLSearchParams({
      name: file.name,
      category: kind,
      source: String(data.get("source") ?? ""),
      proposal: String(data.get("proposal") ?? ""),
      visible: String(data.has("visible")),
    });
    setBusy(true);
    try {
      const response = await fetch("/api/v1/" + path + "documents?" + params, {
        method: "POST",
        body: file,
      });
      if (!response.ok) throw new Error(await response.text());
      await cache.invalidateQueries();
      message("Uploaded");
      form.reset();
    } catch (e) {
      message((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  if (
    billingOnly &&
    !user.Admin &&
    !user.Permissions.some((v) => ["accounting", "invoicing"].includes(v))
  )
    return null;
  return (
    <details>
      <summary>{billingOnly ? "Billing documents" : "Documents"}</summary>
      {files
        .filter((f) => categories.includes(f.category))
        .map((f) => (
          <article key={f.id}>
            {f.category} · {f.name} · v{f.version}{" "}
            {research?.sources?.find((v) => v.id === f.source)?.name}{" "}
            {proposals.find((v) => v.id === f.proposal)?.number}
            {f.verified ? (
              <a href={"/api/v1/" + path + "documents/" + f.id}>Download</a>
            ) : (
              <button
                onClick={() =>
                  api(path + "documents/" + f.id + "/scan", "{}")
                    .then(() => cache.invalidateQueries())
                    .catch((e) => message(e.message))
                }
              >
                Quarantined · Retry scan
              </button>
            )}
          </article>
        ))}
      <form onSubmit={upload}>
        <label>
          Category
          <select value={kind} onChange={(e) => choose(e.target.value)}>
            {categories.map((v) => (
              <option key={v}>{v}</option>
            ))}
          </select>
        </label>
        {kind === "Research" && (
          <label>
            Source
            <select name="source">
              <option value="">None</option>
              {research?.sources?.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </label>
        )}
        {kind === "Proposal" && (
          <label>
            Proposal
            <select name="proposal">
              {proposals.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.number}
                </option>
              ))}
            </select>
          </label>
        )}
        {kind === "Deliverable" && (
          <label>
            <input type="checkbox" name="visible" />
            Select for future customer access
          </label>
        )}
        <label>
          File (same name adds a version)
          <input type="file" name="file" required />
        </label>
        <footer>
          <button disabled={busy}>Upload</button>
          <span role="status">{status}</span>
        </footer>
      </form>
    </details>
  );
}
