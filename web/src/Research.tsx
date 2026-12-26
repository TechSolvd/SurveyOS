import { useState } from "react";
import { Form, Checks, Choice, Pick, useRows, type Option } from "./ui";

type Parcel = {
  id: number;
  identifier: string;
  owner: string;
  kind: string;
  parent: number;
  adjoins: number;
  lot: string;
  subdivision: string;
};
type Source = Option & {
  kind: string;
  recorded: string;
  book: string;
  page: string;
  jurisdiction: string;
  instrument: string;
};
type Finding = {
  id: number;
  parcel: number;
  body: string;
  at: string;
  grantor: string;
  grantee: string;
  deed: number;
  sources: number[];
  kind: string;
  done: boolean;
};
type Production = {
  id: number;
  kind: string;
  label: string;
  notes: string;
  parcel: number;
  source: number;
  replaced: number;
  at: string;
  ordered: string;
  completed: string;
  [key: string]: string | number;
};
export type ResearchData = {
  parcels: Parcel[];
  sources: Source[];
  findings: Finding[];
  production: Production[];
  areas: { units: string; total: string }[];
};
const kinds = [
  "Title block",
  "Adjoiner",
  "Plat",
  "Survey note",
  "Control point",
  "Benchmark",
  "NGS reference",
  "Coordinate system",
  "Legend",
  "Impervious surface",
  "Lot",
  "Review",
];
const control = ["Control point", "Benchmark", "NGS reference", "Coordinate system"];
const coordinates = {
  northing: "Northing",
  easting: "Easting",
  elevation: "Elevation",
  scale: "Scale factor",
};
const reference = {
  system: "Coordinate system",
  horizontal: "Horizontal datum",
  vertical: "Vertical datum",
  geoid: "Geoid",
  bearing: "Basis of bearing",
};
const lot = {
  plan: "House plan",
  homeowner: "Homeowner for title block",
  deliverable: "Deliverable",
};
function productionFields(kind: string): Record<string, string> {
  if (control.includes(kind)) return { ...coordinates, ...reference, units: "Units" };
  if (kind === "Lot") return lot;
  if (kind === "Impervious surface") return { area: "Area", units: "Area units" };
  return {};
}
function ProductionEditor({
  path,
  parcels,
  sources,
  item,
}: {
  path: string;
  parcels: Option[];
  sources: Option[];
  item?: Production;
}) {
  const [kind, choose] = useState(item?.kind ?? kinds[0]);
  return (
    <Form
      path={path + "production"}
      initial={{ corrects: item?.id }}
      label={item ? "Save correction" : "Add record"}
      done={() => choose(kinds[0])}
    >
      <label>
        Record type
        <select name="kind" value={kind} onChange={(e) => choose(e.target.value)}>
          {kinds.map((k) => (
            <option key={k}>{k}</option>
          ))}
        </select>
      </label>
      <label>
        Label
        <input name="label" defaultValue={item?.label} required />
      </label>
      <Pick name="parcel" label="Related parcel" options={parcels} optional value={item?.parcel} />
      <Pick name="source" label="Source" options={sources} optional value={item?.source} />
      {Object.entries(productionFields(kind)).map(([name, title]) => (
        <label key={name}>
          {title}
          <input
            name={name}
            defaultValue={item?.[name]}
            data-nullable={name in coordinates || name === "area" ? "true" : undefined}
          />
        </label>
      ))}
      {kind === "Lot" && (
        <>
          <label>
            Ordered
            <input type="date" name="ordered" defaultValue={item?.ordered} />
          </label>
          <label>
            Completed
            <input type="date" name="completed" defaultValue={item?.completed} />
          </label>
        </>
      )}
      <label>
        Details
        <textarea name="notes" defaultValue={item?.notes} />
      </label>
    </Form>
  );
}
export function Research({
  path,
  site,
}: {
  path: string;
  site: { parcel: string; owner: string; lot: string; subdivision: string };
}) {
  const [data] = useRows<ResearchData>(path + "research");
  const [subject, setSubject] = useState(true);
  const parcels = (data?.parcels ?? []).map((p) => ({
    ...p,
    name: [p.kind, p.identifier, p.owner, p.subdivision, p.lot].filter(Boolean).join(" · "),
  }));
  const sources = data?.sources ?? [];
  const parcelName = (id: number) => parcels.find((p) => p.id === id)?.name;
  const sourceName = (id: number) => sources.find((s) => s.id === id)?.name;
  return (
    <>
      <details>
        <summary>Research and ownership</summary>
        <h2>Parcels</h2>
        {parcels.map((p) => (
          <article key={p.id}>
            {p.name}
            {p.parent && <p>Parent {parcelName(p.parent)}</p>}
            {p.adjoins && <p>Adjoins {parcelName(p.adjoins)}</p>}
          </article>
        ))}
        <Form path={path + "parcels"} label="Add parcel" done={() => setSubject(true)}>
          <label>
            Relationship
            <select name="kind" onChange={(e) => setSubject(e.target.value === "Subject")}>
              <option>Subject</option>
              <option>Parent</option>
              <option>Adjoining</option>
              <option>Lot</option>
            </select>
          </label>
          <label>
            Parcel ID
            <input
              key={"id" + subject}
              name="identifier"
              defaultValue={subject ? site.parcel : ""}
            />
          </label>
          <label>
            Current owner
            <input key={"owner" + subject} name="owner" defaultValue={subject ? site.owner : ""} />
          </label>
          <label>
            Subdivision
            <input name="subdivision" defaultValue={site.subdivision} />
          </label>
          <label>
            Lot number
            <input key={"lot" + subject} name="lot" defaultValue={subject ? site.lot : ""} />
          </label>
          <Pick name="parent" label="Parent parcel" options={parcels} optional />
          <Pick name="adjoins" label="Adjoins" options={parcels} optional />
        </Form>
        <h2>Sources</h2>
        {sources.map((s) => (
          <p key={s.id}>
            {s.kind} · {s.name} · {s.recorded} · {s.jurisdiction} · {s.book}/{s.page} ·{" "}
            {s.instrument}
          </p>
        ))}
        <Form path={path + "sources"} label="Add source">
          <Choice name="kind" label="Source type" options={["Deed", "Plat", "Other"]} />
          <label>
            Source name
            <input name="name" required />
          </label>
          <label>
            Recorded
            <input type="date" name="recorded" />
          </label>
          <label>
            Jurisdiction
            <input name="jurisdiction" />
          </label>
          <label>
            Book
            <input name="book" />
          </label>
          <label>
            Page
            <input name="page" />
          </label>
          <label>
            Instrument number
            <input name="instrument" />
          </label>
        </Form>
        <h2>Research notes and transfers</h2>
        {data?.findings?.map((f) => (
          <article key={f.id}>
            {f.at.slice(0, 10)} · {parcelName(f.parcel)} · {f.kind} {f.done && "✓"} · {f.body}
            <p>
              {f.grantor} {f.grantee && "→ " + f.grantee} {sourceName(f.deed)}{" "}
              {f.sources.map(sourceName).join(", ")}
            </p>
          </article>
        ))}
        <Form path={path + "findings"} label="Record research">
          <Pick name="parcel" options={parcels} label="Parcel" />
          <Choice
            name="kind"
            label="Finding"
            options={[
              "Note",
              "Checklist",
              "Transfer",
              "Easement",
              "Right-of-way",
              "Zoning",
              "Setback",
              "FEMA",
            ]}
          />
          <label>
            Grantor
            <input name="grantor" />
          </label>
          <label>
            Grantee
            <input name="grantee" />
          </label>
          <Pick
            name="deed"
            options={sources.filter((s) => s.kind === "Deed")}
            label="Deed (required for transfer)"
            optional
          />
          <label>
            Details
            <textarea name="body" />
          </label>
          <label>
            <input type="checkbox" name="done" />
            Checklist item complete
          </label>
          <Checks name="sources" options={sources} />
        </Form>
      </details>
      <details>
        <summary>Survey production and review</summary>
        {data?.areas?.map((a) => (
          <p key={a.units}>
            Impervious area {a.total ?? "—"} {a.units}
          </p>
        ))}
        {data?.production?.map((v) => (
          <article key={v.id}>
            <strong>
              {v.kind} · {v.label}
            </strong>{" "}
            {v.replaced ? "(superseded)" : ""}
            <p>
              {parcelName(v.parcel)} {sourceName(v.source)} {v.notes}
            </p>
            <p>
              {Object.entries(productionFields(v.kind))
                .map(([k, title]) => title + " " + (v[k] ?? "—"))
                .join(" · ")}{" "}
              {v.ordered} {v.completed}
            </p>
            {!v.replaced && (
              <details>
                <summary>Correct record</summary>
                <ProductionEditor path={path} parcels={parcels} sources={sources} item={v} />
              </details>
            )}
          </article>
        ))}
        <ProductionEditor path={path} parcels={parcels} sources={sources} />
      </details>
    </>
  );
}
