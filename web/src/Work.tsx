import {
  getDashboardQueryKey,
  getPerformanceQueryKey,
  getBillingProjectsQueryKey,
} from "./api.gen";
import { useServices } from "./api.gen";
import { Schedule, MyTime } from "./Schedule";
import CustomerUpdates from "./CustomerUpdates";
import Documents from "./Documents";
import { Accounts, SiteDetails } from "./Contacts";
import Production from "./Production";
import Research from "./Research";
import Leads from "./Leads";
import { type Lead } from "./api.gen";
import { useQueryClient } from "@tanstack/react-query";
import { textField } from "./lib/form";
import { Overview, Performance, ProjectProgress } from "./Dashboard";
import { useDashboard, remember } from "./api.gen";
import Activity from "./Activity";
import Billing from "./Billing";
import { useState } from "react";
import {
  useWork,
  addClient,
  createWork,
  stage,
  type EmployeeSession,
  type Project,
} from "./api.gen";
import ProposalEditor from "./ProposalEditor";

function stages(job: Project) {
  switch (job.stage) {
    case "Archived":
      return [job.previous];
    case "Hold":
      return [job.previous, "Cancelled"];
    case "Completed":
    case "Cancelled":
      return ["Archived"];
    case "Proposal":
      return [];
    default:
      return [
        "Research",
        "Fieldwork",
        "Drafting",
        "Review",
        "Rework",
        "Delivery",
        "Completed",
        "Hold",
        "Cancelled",
      ].filter((s) => s !== job.stage);
  }
}

export default function Work({ actor }: { actor: EmployeeSession }) {
  const { data, refetch, dataUpdatedAt } = useWork();
  const [office, setOffice] = useState(0);
  const services = useServices({
    query: {
      enabled:
        actor.privileged ||
        actor.permissions.some((p) => ["company", "leads", "projects", "proposals"].includes(p)),
    },
  });
  const [search, setSearch] = useState("");
  const dashboard = useDashboard({
    query: { enabled: actor.privileged || actor.permissions.includes("projects") },
  });
  const [lead, setLead] = useState<Lead>();
  const cache = useQueryClient();
  const [selected, setSelected] = useState(0);
  const [clientKey, setClientKey] = useState(() => crypto.randomUUID());
  const [workKey, setWorkKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading work…</p>;
  const board = data.data;
  const can = (p: string) => actor.privileged || actor.permissions.includes(p);
  async function refreshWork() {
    await refetch();
    void cache.invalidateQueries({ queryKey: getDashboardQueryKey() });
    void cache.invalidateQueries({ queryKey: getPerformanceQueryKey() });
    void cache.invalidateQueries({ queryKey: getBillingProjectsQueryKey() });
  }
  const job = board.projects.find((p) => p.id === selected);
  const progress = dashboard.data?.data?.progress?.find((p) => p.work === selected);
  function open(id: number) {
    setSelected(id);
    if (board.projects.find((p) => p.id === id)?.number)
      void remember({ id })
        .then(() => dashboard.refetch())
        .catch(() => {});
  }
  const jobs = board.projects
    .filter((p) => !office || p.site.office === office)
    .filter((p) =>
      [
        p.number,
        p.proposal,
        p.site.name,
        p.client,
        p.stage,
        p.status,
        p.site.parcel,
        p.site.address,
      ]
        .join(" ")
        .toLowerCase()
        .includes(search.toLowerCase()),
    );
  return (
    <section>
      {dashboard.data?.status === 200 && (
        <Overview data={dashboard.data.data} board={board} open={open} />
      )}
      {can("performance") && <Performance />}
      {can("scheduling") && <Schedule offices={board.offices} />}
      {can("time") && <MyTime />}
      {can("leads") && <Leads offices={board.offices} convert={setLead} />}
      {lead && (
        <p>
          Intake for {lead.prospect}{" "}
          <button onClick={() => setLead(undefined)}>Clear inquiry</button>
        </p>
      )}
      <h2 id="work">Work board</h2>
      <datalist id="services">
        {services.data?.data?.services
          ?.filter((s) => s.active)
          .map((s) => (
            <option key={s.id} value={s.name} />
          ))}
      </datalist>
      <label>
        Filter by office
        <select value={office} onChange={(e) => setOffice(Number(e.target.value))}>
          <option value={0}>All authorized offices</option>
          {board.offices.map((o) => (
            <option key={o.id} value={o.id}>
              {o.name}
            </option>
          ))}
        </select>
      </label>
      {can("clients") && (
        <Accounts billing={can("accounting") || can("invoicing")} refresh={refetch} board={board} />
      )}
      <p role="status">{message}</p>
      {can("clients") && (
        <details key={lead?.id}>
          <summary>New client</summary>
          <form
            onSubmit={async (event) => {
              event.preventDefault();
              const form = event.currentTarget;
              const fields = new FormData(form);
              const value = (key: string) => textField(fields, key);
              try {
                const result = await addClient({
                  key: clientKey,
                  office: Number(value("office")),
                  name: value("name"),
                  company: fields.has("company"),
                  billing: value("billing"),
                  contact: value("contact"),
                  email: value("email"),
                  phone: value("phone"),
                });
                if (result.status !== 204) throw new Error();
                setClientKey(crypto.randomUUID());
                form.reset();
                await refetch();
                setMessage("Client added.");
              } catch {
                setMessage("Client not added. Check the office and contact information.");
              }
            }}
          >
            <label>
              Office{" "}
              <select name="office" defaultValue={lead?.office} required>
                {board.offices.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <input type="checkbox" name="company" /> Company
            </label>
            <div className="permissions">
              {["name", "contact", "email", "phone", "billing"].map((name) => (
                <label key={name}>
                  {name}
                  <input
                    defaultValue={
                      name === "name"
                        ? lead?.prospect
                        : name === "email"
                          ? lead?.email
                          : name === "phone"
                            ? lead?.phone
                            : ""
                    }
                    name={name}
                    required={name === "name"}
                  />
                </label>
              ))}
            </div>
            <button>Add client</button>
          </form>
        </details>
      )}
      {(can("projects") || can("proposals")) && (
        <details key={lead?.id} open={!!lead}>
          <summary>New project or proposal</summary>
          <form
            onSubmit={async (event) => {
              event.preventDefault();
              const form = event.currentTarget;
              const fields = new FormData(form);
              const value = (key: string) => textField(fields, key);
              const client = board.clients.find((c) => c.id === Number(value("client")));
              if (!client || !(value("address") || value("parcel"))) {
                setMessage("Choose a client and enter a street address or parcel ID.");
                return;
              }
              try {
                const result = await createWork({
                  key: workKey,
                  lead: lead?.id ?? 0,
                  leadVersion: lead?.version ?? 0,
                  proposed: value("type") === "proposal",
                  site: {
                    version: 0,
                    client: client.id,
                    office: client.office,
                    name: value("name"),
                    service: value("service"),
                    owner: value("owner"),
                    address: value("address"),
                    city: value("city"),
                    county: value("county"),
                    state: value("state"),
                    zip: value("zip"),
                    township: value("township"),
                    parcel: value("parcel"),
                    taxMap: value("taxMap"),
                    subdivision: value("subdivision"),
                    lot: value("lot"),
                    notes: value("notes"),
                  },
                });
                if (result.status !== 204) throw new Error();
                setWorkKey(crypto.randomUUID());
                setLead(undefined);
                void cache.invalidateQueries();
                form.reset();
                await refetch();
                setMessage("Work created.");
              } catch {
                setMessage("Work not saved. Check the site information.");
              }
            }}
          >
            <label>
              Ordering client{" "}
              <select name="client" required>
                {board.clients
                  .filter((c) => !lead || c.office === lead.office)
                  .map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name} · {board.offices.find((o) => o.id === c.office)?.name}
                    </option>
                  ))}
              </select>
            </label>
            <label>
              Work type{" "}
              <select name="type">
                {can("projects") && <option value="direct">Direct project</option>}
                {can("proposals") && <option value="proposal">Proposal</option>}
              </select>
            </label>
            <div className="permissions">
              {[
                "name",
                "service",
                "owner",
                "address",
                "city",
                "county",
                "state",
                "zip",
                "township",
                "parcel",
                "taxMap",
                "subdivision",
                "lot",
                "notes",
              ].map((name) => (
                <label key={name}>
                  {name === "taxMap" ? "Tax map" : name}
                  <input
                    defaultValue={
                      name === "name"
                        ? lead?.prospect
                        : name === "address"
                          ? lead?.property
                          : name === "parcel"
                            ? lead?.parcel
                            : name === "service"
                              ? lead?.service
                              : name === "notes"
                                ? lead?.notes
                                : ""
                    }
                    name={name}
                    list={name === "service" ? "services" : undefined}
                    required={name === "name" || name === "service"}
                  />
                </label>
              ))}
            </div>
            <button>Create work</button>
          </form>
        </details>
      )}
      <label>
        Search work{" "}
        <input type="search" value={search} onChange={(e) => setSearch(e.target.value)} />
      </label>
      <div className="workspace">
        <aside>
          {jobs.map((p) => (
            <button key={p.id} onClick={() => open(p.id)}>
              {p.number || p.proposal} · {p.site.name}
              <br />
              {p.client} · {p.stage === "Proposal" ? p.status : p.stage}
            </button>
          ))}
        </aside>
        {job && (
          <article key={job.id}>
            <h2>
              {job.number || job.proposal} · {job.site.name}
            </h2>
            <p>
              {job.client} · {job.site.service}
            </p>
            <p>
              {[job.site.address, job.site.city, job.site.state, job.site.zip, job.site.parcel]
                .filter(Boolean)
                .join(" · ")}
            </p>
            <p>{job.site.notes}</p>
            <p>
              Age {Math.floor((dataUpdatedAt - Date.parse(job.created)) / 86400000)} days ·{" "}
              {job.stage} since {new Date(job.since).toLocaleDateString()} (
              {Math.floor((dataUpdatedAt - Date.parse(job.since)) / 86400000)} days)
            </p>
            {stages(job).length > 0 && (
              <form
                onSubmit={async (event) => {
                  event.preventDefault();
                  const target = textField(new FormData(event.currentTarget), "stage");
                  try {
                    await stage({ id: job.id, version: job.version, stage: target });
                    await refreshWork();
                    setMessage("Stage updated.");
                  } catch {
                    setMessage("Unable to change stage. Reload the project.");
                  }
                }}
              >
                <label>
                  Next stage{" "}
                  <select name="stage" required>
                    <option value="">Choose stage</option>
                    {stages(job).map((s) => (
                      <option key={s}>{s}</option>
                    ))}
                  </select>
                </label>
                <button>Update stage</button>
              </form>
            )}
            {can("proposals") && (
              <ProposalEditor key={job.version} job={job} refresh={refreshWork} />
            )}
            {job.number && (can("payments") || can("invoicing") || can("accounting")) && (
              <Billing
                work={job.id}
                archived={job.stage === "Archived"}
                invoices={can("invoicing")}
                payments={can("payments")}
              />
            )}
            {job.number && can("projects") && (
              <Activity
                actor={actor}
                job={job}
                zone={board.offices.find((o) => o.id === job.site.office)?.zone}
              />
            )}
            {progress && <ProjectProgress progress={progress} refresh={dashboard.refetch} />}
            {job.number && can("research") && <Research job={job} />}
            {job.number && can("production") && (
              <Production job={job} researchAccess={can("research")} />
            )}
            {job.number && can("projects") && <SiteDetails job={job} refresh={refetch} />}
            {can("documents") && <Documents job={job} actor={actor} />}
            {job.number && can("projects") && <CustomerUpdates work={job.id} />}
          </article>
        )}
      </div>
    </section>
  );
}
