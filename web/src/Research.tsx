import { checkFinding } from "./api.gen";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { research, addParcel, addSource, addFinding, type Project } from "./api.gen";
import { textField } from "./lib/form";

export default function Research({ job }: { job: Project }) {
  const work = job.id;
  const { data, refetch } = useQuery({
    queryKey: ["research", work],
    queryFn: () => research({ id: work }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading research…</p>;
  const { parcels, sources, findings } = data.data;
  const parcelOptions = parcels.map((p) => (
    <option key={p.id} value={p.id}>
      {p.identifier} · {p.owner}
    </option>
  ));
  async function save(request: Promise<{ status: number }>, form: HTMLFormElement) {
    try {
      if ((await request).status !== 204) throw new Error();
      setKey(crypto.randomUUID());
      form.reset();
      await refetch();
      setMessage("Research saved.");
    } catch {
      setMessage(
        "Check the parcel, project stage and source. Transfers require a deed, grantor and grantee.",
      );
    }
  }
  const subject = !parcels.some((p) => p.relationship === "Subject");
  return (
    <details>
      <summary>Research</summary>
      <p role="status">{message}</p>
      {parcels.map((p) => (
        <fieldset key={p.id}>
          <legend>
            {p.relationship} · {p.identifier}
          </legend>
          <p>
            {p.owner} · {p.subdivision} {p.lot}{" "}
            {p.parent !== 0 &&
              " · Parent " + parcels.find((parent) => parent.id === p.parent)?.identifier}
          </p>
          {findings
            .filter((f) => f.parcel === p.id)
            .map((f) => (
              <p key={f.id}>
                {f.kind === "Checklist" && (
                  <button
                    onClick={async () => {
                      try {
                        await checkFinding({ work, id: f.id, checked: !f.checked });
                        await refetch();
                      } catch {
                        setMessage("Cannot change the checklist item.");
                      }
                    }}
                  >
                    {f.checked ? "Reopen" : "Complete"}
                  </button>
                )}
                {new Date(f.created).toLocaleDateString()} · {f.kind} {f.checked && "✓"}{" "}
                {f.grantor && f.grantor + " → " + f.grantee} · {f.note}{" "}
                {sources.find((s) => s.id === f.source)?.reference}
              </p>
            ))}
        </fieldset>
      ))}
      {sources.map((s) => (
        <p key={s.id}>
          {s.kind} · {s.reference} · {s.jurisdiction} {s.recorded} {s.book}/{s.page} {s.instrument}
        </p>
      ))}
      <details>
        <summary>Add parcel</summary>
        <form
          key={String(subject)}
          onSubmit={(event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            const field = (name: string) => textField(fields, name);
            void save(
              addParcel({
                id: 0,
                key,
                work,
                relationship: field("relationship"),
                identifier: field("identifier"),
                owner: field("owner"),
                parent: Number(field("parent")),
                subdivision: field("subdivision"),
                lot: field("lot"),
              }),
              event.currentTarget,
            );
          }}
        >
          <label>
            Relationship
            <select name="relationship" defaultValue={subject ? "Subject" : "Adjoining"}>
              <option>Subject</option>
              <option>Parent</option>
              <option>Adjoining</option>
            </select>
          </label>
          <label>
            Parent
            <select name="parent">
              <option value="">None</option>
              {parcelOptions}
            </select>
          </label>
          <label>
            Parcel ID
            <input name="identifier" required defaultValue={subject ? job.site.parcel : ""} />
          </label>
          {(["owner", "subdivision", "lot"] as const).map((field) => (
            <label key={field}>
              {field}
              <input name={field} defaultValue={subject ? job.site[field] : ""} />
            </label>
          ))}
          <button>Add parcel</button>
        </form>
      </details>
      <details>
        <summary>Add source</summary>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            const field = (name: string) => textField(fields, name);
            void save(
              addSource({
                id: 0,
                key,
                work,
                kind: field("kind"),
                reference: field("reference"),
                jurisdiction: field("jurisdiction"),
                book: field("book"),
                page: field("page"),
                instrument: field("instrument"),
                recorded: field("recorded"),
              }),
              event.currentTarget,
            );
          }}
        >
          <label>
            Source type
            <select name="kind">
              <option>Deed</option>
              <option>Plat</option>
              <option>Other</option>
            </select>
          </label>
          {["reference", "jurisdiction", "book", "page", "instrument"].map((name) => (
            <label key={name}>
              {name}
              <input name={name} required={name === "reference"} />
            </label>
          ))}
          <label>
            Recorded
            <input type="date" name="recorded" />
          </label>
          <button>Add source</button>
        </form>
      </details>
      <details>
        <summary>Record finding</summary>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            const field = (name: string) => textField(fields, name);
            void save(
              addFinding({
                id: 0,
                key,
                work,
                created: "",
                parcel: Number(field("parcel")),
                source: Number(field("source")),
                kind: field("kind"),
                grantor: field("grantor"),
                grantee: field("grantee"),
                note: field("note"),
                checked: fields.has("checked"),
              }),
              event.currentTarget,
            );
          }}
        >
          <label>
            Parcel
            <select required name="parcel">
              {parcelOptions}
            </select>
          </label>
          <label>
            Source
            <select name="source">
              <option value="">None</option>
              {sources.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.reference}
                </option>
              ))}
            </select>
          </label>
          <label>
            Type
            <select name="kind">
              {[
                "Note",
                "Transfer",
                "Plat",
                "Easement",
                "Right-of-way",
                "Zoning",
                "Setback",
                "FEMA",
                "Checklist",
              ].map((k) => (
                <option key={k}>{k}</option>
              ))}
            </select>
          </label>
          <label>
            Grantor
            <input name="grantor" />
          </label>
          <label>
            Grantee
            <input name="grantee" />
          </label>
          <label>
            Notes
            <textarea name="note" />
          </label>
          <label>
            <input type="checkbox" name="checked" /> Checklist item complete
          </label>
          <button>Record finding</button>
        </form>
      </details>
    </details>
  );
}
