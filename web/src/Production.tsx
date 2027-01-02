import { type Control, type Lot } from "./api.gen";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  production,
  research,
  saveSettings,
  addControl,
  addLot,
  saveItem,
  saveDeliverable,
  type Project,
  type PlatItem,
} from "./api.gen";
import { textField } from "./lib/form";

export default function Production({
  job,
  researchAccess,
}: {
  job: Project;
  researchAccess: boolean;
}) {
  const work = job.id;
  const { data, refetch } = useQuery({
    queryKey: ["production", work],
    queryFn: () => production({ id: work }),
  });
  const sources = useQuery({
    queryKey: ["research", work],
    queryFn: () => research({ id: work }),
    enabled: researchAccess,
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  const [edit, setEdit] = useState<PlatItem>();
  const [point, setPoint] = useState<Control>();
  const [lot, setLot] = useState<Lot>();
  if (data?.status !== 200) return <p>Loading production…</p>;
  const { settings, control, lots, items, deliverables, totalArea } = data.data;
  async function save(request: Promise<{ status: number }>, form?: HTMLFormElement) {
    try {
      if ((await request).status !== 204) throw new Error();
      form?.reset();
      setKey(crypto.randomUUID());
      await refetch();
      setMessage("Saved.");
      return true;
    } catch {
      setMessage("Check the project stage, dates and entry details.");
      return false;
    }
  }
  return (
    <details>
      <summary>Survey production</summary>
      <p role="status">{message}</p>
      <details>
        <summary>Title block and reference system</summary>
        <p>
          {job.site.owner} · {job.site.subdivision} · {job.site.lot}
        </p>
        <form
          key={settings.version}
          onSubmit={(event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            const value = (name: string) => textField(fields, name);
            void save(
              saveSettings({
                ...settings,
                titleBlock: value("titleBlock"),
                coordinateSystem: value("coordinateSystem"),
                horizontalDatum: value("horizontalDatum"),
                verticalDatum: value("verticalDatum"),
                units: value("units"),
                geoid: value("geoid"),
                scaleFactor: value("scaleFactor"),
                bearingBasis: value("bearingBasis"),
              }),
            );
          }}
        >
          {(
            [
              "titleBlock",
              "coordinateSystem",
              "horizontalDatum",
              "verticalDatum",
              "units",
              "geoid",
              "scaleFactor",
              "bearingBasis",
            ] as const
          ).map((k) => (
            <label key={k}>
              {k.replace(/[A-Z]/g, " $&")}
              <input name={k} defaultValue={settings[k]} />
            </label>
          ))}
          <button>Save settings</button>
        </form>
      </details>
      <details>
        <summary>Control points and benchmarks</summary>
        {control.map((p) => (
          <p key={p.id}>
            {p.label} {p.benchmark && "Benchmark"} · N {p.northing || "—"} E {p.easting || "—"} Z{" "}
            {p.elevation || "—"} · {p.ngs} {p.notes}
            <button onClick={() => setPoint(p)}>Edit point</button>
          </p>
        ))}
        <form
          key={point?.id ?? 0}
          onSubmit={async (event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            const value = (name: string) => textField(fields, name);
            if (
              await save(
                addControl({
                  work,
                  id: point?.id ?? 0,
                  version: point?.version ?? 0,
                  key,
                  label: value("label"),
                  northing: value("northing"),
                  easting: value("easting"),
                  elevation: value("elevation"),
                  ngs: value("NGS"),
                  notes: value("notes"),
                  benchmark: fields.has("benchmark"),
                }),
                event.currentTarget,
              )
            )
              setPoint(undefined);
          }}
        >
          {(["label", "northing", "easting", "elevation", "NGS", "notes"] as const).map((k) => (
            <label key={k}>
              {k}
              <input
                name={k}
                defaultValue={point?.[k === "NGS" ? "ngs" : k]}
                required={k === "label"}
              />
            </label>
          ))}
          <label>
            <input type="checkbox" name="benchmark" defaultChecked={point?.benchmark} /> Benchmark
          </label>
          <button>{point ? "Save point" : "Add point"}</button>
        </form>
      </details>
      <details>
        <summary>Plat, notes and review</summary>
        {sources.data?.data.parcels
          .filter((p) => p.relationship === "Adjoining")
          .map((p) => (
            <p key={p.id}>
              Adjoiner · {p.identifier} · {p.owner}
            </p>
          ))}
        {items.map((p) => (
          <p key={p.id}>
            {p.kind} · {p.label} · {p.details} {p.area}{" "}
            {sources.data?.data.sources.find((s) => s.id === p.source)?.reference}{" "}
            <button onClick={() => setEdit(p)}>Correct</button>
          </p>
        ))}
        <p>
          Recorded impervious area · {totalArea || "—"}{" "}
          {settings.units && "square " + settings.units}
        </p>
        <form
          key={edit?.id ?? 0}
          onSubmit={async (event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            const value = (name: string) => textField(fields, name);
            if (
              await save(
                saveItem({
                  work,
                  key,
                  id: edit?.id ?? 0,
                  version: edit?.version ?? 0,
                  kind: edit?.kind ?? value("kind"),
                  label: value("label"),
                  details: value("details"),
                  area: value("area"),
                  source: researchAccess ? Number(value("source")) : (edit?.source ?? 0),
                }),
                event.currentTarget,
              )
            )
              setEdit(undefined);
          }}
        >
          <label>
            Type
            <select name="kind" disabled={!!edit} defaultValue={edit?.kind}>
              {["Plat", "Survey note", "Legend", "Impervious surface", "Review"].map((k) => (
                <option key={k}>{k}</option>
              ))}
            </select>
          </label>
          <label>
            Label
            <input name="label" required defaultValue={edit?.label} />
          </label>
          <label>
            Details
            <textarea name="details" defaultValue={edit?.details} />
          </label>
          <label>
            Impervious area
            <input name="area" defaultValue={edit?.area} />
          </label>
          {researchAccess && (
            <label>
              Source
              <select name="source" defaultValue={edit?.source}>
                <option value="">None</option>
                {sources.data?.data.sources.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.reference}
                  </option>
                ))}
              </select>
            </label>
          )}
          <button>Save item</button>
        </form>
      </details>
      <details>
        <summary>Subdivision lots</summary>
        {lots.map((l) => (
          <fieldset key={l.id}>
            <legend>
              Lot {l.number} · {l.housePlan} · {l.homeowner}
            </legend>
            <button onClick={() => setLot(l)}>Edit lot</button>
            {deliverables
              .filter((d) => d.lot === l.id)
              .map((d) => (
                <div key={d.id}>
                  {d.name} · Ordered {d.ordered}
                  {d.completed ? (
                    " · Completed " + d.completed
                  ) : (
                    <form
                      onSubmit={(event) => {
                        event.preventDefault();
                        void save(
                          saveDeliverable({
                            ...d,
                            completed: textField(new FormData(event.currentTarget), "completed"),
                          }),
                        );
                      }}
                    >
                      <label>
                        Completed
                        <input required name="completed" type="date" />
                      </label>
                      <button>Complete deliverable</button>
                    </form>
                  )}
                </div>
              ))}
            <form
              onSubmit={(event) => {
                event.preventDefault();
                const fields = new FormData(event.currentTarget);
                void save(
                  saveDeliverable({
                    work,
                    key,
                    id: 0,
                    lot: l.id,
                    name: textField(fields, "name"),
                    ordered: textField(fields, "ordered"),
                    completed: "",
                  }),
                  event.currentTarget,
                );
              }}
            >
              <label>
                Deliverable
                <input name="name" required />
              </label>
              <label>
                Ordered
                <input type="date" name="ordered" required />
              </label>
              <button>Add deliverable</button>
            </form>
          </fieldset>
        ))}
        <form
          key={lot?.id ?? 0}
          onSubmit={async (event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            if (
              await save(
                addLot({
                  work,
                  key,
                  id: lot?.id ?? 0,
                  version: lot?.version ?? 0,
                  number: textField(fields, "number"),
                  homeowner: textField(fields, "homeowner"),
                  housePlan: textField(fields, "plan"),
                }),
                event.currentTarget,
              )
            )
              setLot(undefined);
          }}
        >
          <label>
            Lot number
            <input required name="number" defaultValue={lot?.number} />
          </label>
          <label>
            House plan
            <input name="plan" defaultValue={lot?.housePlan} />
          </label>
          <label>
            Homeowner
            <input name="homeowner" defaultValue={lot?.homeowner} />
          </label>
          <button>{lot ? "Save lot" : "Add lot"}</button>
        </form>
      </details>
    </details>
  );
}
