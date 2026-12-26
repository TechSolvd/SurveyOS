import { Documents } from "./Documents";
import { Research } from "./Research";
import { Billing, financial, Lifecycle } from "./Billing";
import { Schedule } from "./Schedule";
import { useState } from "react";
import { Form, Pick, Choice, useRows, type Option, type User } from "./ui";

type Client = Option & {
  office: number;
  kind: string;
  email: string;
  phone: string;
  billing: string;
  revision: number;
};
type Contact = Option & { client: number; email: string; phone: string };
type Site = Option & {
  client: number;
  service: string;
  owner: string;
  address: string;
  city: string;
  county: string;
  state: string;
  zip: string;
  township: string;
  parcel: string;
  tax_map: string;
  subdivision: string;
  lot: string;
  notes: string;
  revision: number;
  lead: number;
  status: string;
  reminder: string;
  source: string;
  fee: string;
  lead_revision: number;
  followups: { at: string; notes: string; status: string }[];
};
export type Project = Option & {
  site: number;
  client: number;
  office: number;
  started: string;
  display: string;
  customer: string;
  address: string;
  parcel: string;
  service: string;
  stage: string;
  zone: string;
  held: boolean;
  archived: boolean;
  revision: number;
  age: number;
  stage_days: number;
  viewed: string;
  hours: number;
  points: number;
  collected: number;
  deadline: string;
};
type Terms = {
  scope: string;
  assumptions: string;
  exclusions: string;
  amount: string;
  deposit: string;
  timeline: string;
  notes: string;
  revision: number;
};
type Proposal = {
  id: number;
  revision: number;
  number: string;
  status: string;
  versions: Terms[];
  maker: string;
  decided: string;
  evidence: string;
};

function SiteEditor({
  client,
  site,
  done,
}: {
  client: number;
  site?: Site;
  done: (id: number) => void;
}) {
  return (
    <Form
      path="sites"
      initial={{ client, id: site?.id, revision: site?.revision }}
      done={done}
      key={site?.revision}
    >
      <label>
        Project name
        <input name="name" required defaultValue={site?.name} />
      </label>
      <label>
        Survey type or service
        <input name="service" required defaultValue={site?.service} />
      </label>
      <label>
        Property owner
        <input name="owner" defaultValue={site?.owner} />
      </label>
      <label>
        Street address or enter parcel below
        <input name="address" defaultValue={site?.address} />
      </label>
      <label>
        City
        <input name="city" defaultValue={site?.city} />
      </label>
      <label>
        County
        <input name="county" defaultValue={site?.county} />
      </label>
      <label>
        State
        <input name="state" defaultValue={site?.state} />
      </label>
      <label>
        ZIP code
        <input name="zip" defaultValue={site?.zip} />
      </label>
      <label>
        Township
        <input name="township" defaultValue={site?.township} />
      </label>
      <label>
        Parcel ID
        <input name="parcel" defaultValue={site?.parcel} />
      </label>
      <label>
        Tax map
        <input name="taxMap" defaultValue={site?.tax_map} />
      </label>
      <label>
        Subdivision
        <input name="subdivision" defaultValue={site?.subdivision} />
      </label>
      <label>
        Lot
        <input name="lot" defaultValue={site?.lot} />
      </label>
      <label>
        Notes
        <textarea name="notes" defaultValue={site?.notes} />
      </label>
    </Form>
  );
}
type Open = { open: (id: number) => void };
export function Intake({ open, user }: Open & { user: User }) {
  const clients = useRows<Client>("clients");
  const contacts = useRows<Contact>("contacts");
  const offices = useRows("offices").filter((o) => user.Admin || user.Offices.includes(o.id));
  const sites = useRows<Site>("sites");
  const [query, search] = useState("");
  const [client, select] = useState(0);
  const [site, choose] = useState(0);
  const c = clients.find((v) => v.id === client);
  const s = sites.find((v) => v.id === site);
  const matches = (value: string) => value.toLowerCase().includes(query.toLowerCase());
  return (
    <>
      <label>
        Search clients and inquiries
        <input type="search" value={query} onChange={(e) => search(e.target.value)} />
      </label>
      <nav>
        <button
          onClick={() => {
            select(0);
            choose(0);
          }}
        >
          New client
        </button>
        {clients
          .filter((v) => matches(v.name + " " + v.email))
          .map((v) => (
            <button
              key={v.id}
              onClick={() => {
                select(v.id);
                choose(0);
              }}
            >
              {v.name}
            </button>
          ))}
      </nav>
      <h2>{c?.name ?? "New client"}</h2>
      <Form path="clients" key={client + "-" + c?.revision} initial={c} done={select}>
        {!c && <Pick name="office" label="Office" options={offices} />}
        <Choice
          name="kind"
          label="Client type"
          options={["Individual", "Company"]}
          value={c?.kind}
        />
        <label>
          Client name
          <input required name="name" defaultValue={c?.name} />
        </label>
        <label>
          Email
          <input name="email" type="email" defaultValue={c?.email} />
        </label>
        <label>
          Phone
          <input name="phone" defaultValue={c?.phone} />
        </label>
        <label>
          Billing address and instructions
          <textarea name="billing" defaultValue={c?.billing} />
        </label>
      </Form>
      {c && (
        <section key={client}>
          <details>
            <summary>Contacts</summary>
            {contacts
              .filter((v) => v.client === client)
              .map((v) => (
                <p key={v.id}>
                  {v.name} · {v.phone} · {v.email}
                </p>
              ))}
            <Form path="contacts" initial={{ client }} label="Add contact">
              <label>
                Contact name
                <input required name="name" />
              </label>
              <label>
                Phone
                <input name="phone" />
              </label>
              <label>
                Email
                <input type="email" name="email" />
              </label>
              <label>
                <input type="checkbox" name="primary" />
                Primary contact
              </label>
              <label>
                <input type="checkbox" name="manager" />
                Project manager
              </label>
              <label>
                <input type="checkbox" name="accounting" />
                Accounting contact
              </label>
            </Form>
          </details>
          <h2>Sites</h2>
          <nav>
            <button onClick={() => choose(0)}>New site</button>
            {sites
              .filter((v) => v.client === client)
              .map((v) => (
                <button key={v.id} onClick={() => choose(v.id)}>
                  {v.name}
                </button>
              ))}
          </nav>
          <SiteEditor key={site} site={s} client={client} done={choose} />
          {s && (
            <section key={site}>
              {!s.lead && (
                <details>
                  <summary>Record inquiry</summary>
                  <Form path="intake" initial={{ site, kind: "Inquiry" }}>
                    <label>
                      Inquiry source
                      <input name="source" />
                    </label>
                    <label>
                      Estimated fee ($)
                      <input name="fee" data-nullable="true" inputMode="decimal" />
                    </label>
                    <label>
                      Follow up
                      <input name="reminder" type="date" />
                    </label>
                  </Form>
                </details>
              )}
              {s.lead > 0 && (
                <>
                  <h2>
                    {s.status} · {s.source} {s.fee && "$" + s.fee}
                  </h2>
                  {s.followups?.map((v) => (
                    <p key={v.at}>
                      {v.at.slice(0, 10)} · {v.status} · {v.notes}
                    </p>
                  ))}
                  {s.status !== "Converted" && (
                    <Form
                      path="followups"
                      key={s.lead_revision}
                      initial={{ id: s.lead, revision: s.lead_revision }}
                      label="Record follow-up"
                    >
                      <Choice
                        name="status"
                        label="Status"
                        value={s.status}
                        options={["Inquiry", "Qualified", "Lost", "Archived"]}
                      />
                      <label>
                        Next follow-up
                        <input type="date" name="reminder" defaultValue={s.reminder} />
                      </label>
                      <label>
                        Outcome
                        <textarea name="notes" />
                      </label>
                    </Form>
                  )}
                </>
              )}
              {(!s.lead || ["Qualified", "Converted"].includes(s.status)) && (
                <Form path="intake" initial={{ site }} done={open} label="Create work">
                  <Choice name="kind" label="Work type" options={["Direct", "Proposal"]} />
                </Form>
              )}
            </section>
          )}
        </section>
      )}
      <h2>Inquiries</h2>
      {sites
        .filter((v) => v.lead && matches(v.name + " " + v.status + " " + v.source))
        .map((v) => (
          <article key={v.id}>
            <button
              onClick={() => {
                select(v.client);
                choose(v.id);
              }}
            >
              {v.name}
            </button>{" "}
            {v.status} · {v.reminder}
          </article>
        ))}
    </>
  );
}
function ProposalEditor({ path, p, estimate }: { path: string; p?: Proposal; estimate?: string }) {
  const v = p?.versions?.[0];
  return (
    <Form
      path={path + "terms"}
      initial={{ id: p?.id, revision: p?.revision }}
      label={p ? "Save revision" : "Create change order"}
    >
      <label>
        Scope
        <textarea name="scope" required defaultValue={v?.scope} />
      </label>
      <label>
        Exclusions
        <textarea name="exclusions" defaultValue={v?.exclusions} />
      </label>
      <label>
        Assumptions
        <textarea name="assumptions" defaultValue={v?.assumptions} />
      </label>
      <label>
        Fee ($)
        <input name="fee" inputMode="decimal" required defaultValue={v?.amount ?? estimate} />
      </label>
      <label>
        Deposit terms
        <input name="deposit" defaultValue={v?.deposit} />
      </label>
      <label>
        Timeline
        <input name="timeline" defaultValue={v?.timeline} />
      </label>
      <label>
        Internal notes
        <textarea name="notes" defaultValue={v?.notes} />
      </label>
    </Form>
  );
}
export function Board({ open }: Open) {
  const projects = useRows<Project>("projects");
  const [query, search] = useState("");
  const [archive, toggle] = useState(false);
  return (
    <>
      <label>
        Find work
        <input
          type="search"
          placeholder="Number, client, parcel, stage…"
          onChange={(e) => search(e.target.value)}
        />
      </label>
      <label>
        <input type="checkbox" checked={archive} onChange={(e) => toggle(e.target.checked)} />
        Archived jobs
      </label>
      {projects
        .filter(
          (p) =>
            p.archived === archive &&
            [p.display, p.name, p.customer, p.parcel, p.address, p.stage]
              .join(" ")
              .toLowerCase()
              .includes(query.toLowerCase()),
        )
        .map((p) => (
          <article key={p.id}>
            <button onClick={() => open(p.id)}>
              {p.display} · {p.name}
            </button>{" "}
            {p.customer} · {p.held ? "On hold" : p.stage} · {p.deadline}
          </article>
        ))}
    </>
  );
}
export function Workspace({ id, user }: { id: number; user: User }) {
  const path = "projects/" + id + "/";
  const p = useRows<Project>("projects").find((v) => v.id === id);
  const s = useRows<Site>("sites").find((v) => v.id === p?.site);
  const c = useRows<Client>("clients").find((v) => v.id === p?.client);
  const proposals = useRows<Proposal>(path + "proposals");
  const history = useRows<{ id: number; at: string; name: string; action: string }>(
    path + "history",
  );
  if (!p || !s || !c) return <p>Loading project…</p>;
  return (
    <>
      <h2>
        {p.display} · {p.name}
      </h2>
      <article>
        {p.service} · {p.held ? "On hold" : p.stage} · {p.age} days old · {p.stage_days} days in
        stage
        <p>
          {c.name} · {c.email} · {c.phone}
        </p>
        <p>
          {s.address} {s.city} {s.state} {s.zip} · {s.county} · Parcel {s.parcel} · Owner {s.owner}
        </p>
        <p>{s.notes}</p>
      </article>
      <details>
        <summary>Property details</summary>
        <SiteEditor site={s} client={c.id} done={() => {}} />
      </details>
      <Lifecycle p={p} />
      {financial(user) && (
        <details>
          <summary>Billing</summary>
          <Billing project={p.id} user={user} />
        </details>
      )}
      <Schedule p={p} user={user} />
      <Documents path={path} user={user} />
      {p.started && <Research path={path} site={s} />}
      <details open={p.stage === "Proposed"}>
        <summary>Proposals and change orders</summary>
        {proposals.map((a) => (
          <article key={a.id + "-" + a.revision}>
            <h2>
              {a.number} · {a.status}
            </h2>
            {a.versions?.map((v) => (
              <p key={v.revision}>
                {v.scope} · ${v.amount} · {v.deposit} · {v.timeline} · {v.assumptions} ·{" "}
                {v.exclusions} · {v.notes}
              </p>
            ))}
            {a.maker ? (
              <p>
                {a.maker} · {a.decided} · {a.evidence}
              </p>
            ) : (
              <>
                <ProposalEditor path={path} p={a} estimate={s.fee} />
                {a.versions && (
                  <>
                    <Form
                      path={path + "decision"}
                      initial={{ id: a.id, revision: a.revision, status: "Sent" }}
                      label="Mark sent"
                    >
                      {null}
                    </Form>
                    <Form
                      path={path + "decision"}
                      initial={{ id: a.id, revision: a.revision }}
                      label="Record decision"
                    >
                      <Choice
                        name="status"
                        label="Customer decision"
                        options={["Accepted", "Rejected"]}
                      />
                      <label>
                        Decision maker
                        <input name="maker" required />
                      </label>
                      <label>
                        Date
                        <input name="decided" type="date" required />
                      </label>
                      <label>
                        Evidence
                        <input name="evidence" required />
                      </label>
                    </Form>
                  </>
                )}
              </>
            )}
          </article>
        ))}
        {p.started && !p.archived && <ProposalEditor path={path} />}
      </details>
      <details>
        <summary>Project history</summary>
        {history.map((v) => (
          <p key={v.id}>
            {v.at.slice(0, 10)} · {v.name} · {v.action}
          </p>
        ))}
      </details>
    </>
  );
}
