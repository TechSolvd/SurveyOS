import { useState } from "react";
import { allowed, useRows, type EmployeeAccess } from "../api";
import { Form, Pick } from "../components/Form";
import type { Role } from "./ApplicationAdmin";

interface Office {
  id: number;
  name: string;
  zone: string;
  address: string;
  revision: number;
}
interface Staff {
  id: number;
  name: string;
  title: string;
  initials: string;
  subject: string;
  email: string;
  phone: string;
  active: boolean;
  revision: number;
  role: number;
  offices: number[];
}
const titles = ["IT", "Office Admin", "Researcher", "Survey Technician", "CAD Technician", "PLS"];

function Employees({ user, offices }: { user: EmployeeAccess; offices: Office[] }) {
  const employees = useRows<Staff>("employees");
  const roles = useRows<Role>("roles");
  const [id, select] = useState(0);
  const e = employees.find((v) => v.id === id);
  return (
    <>
      <h2>Employees</h2>
      <nav>
        <button onClick={() => select(0)}>New employee</button>
        {employees
          .filter((v) => user.Admin || v.id !== user.ID)
          .map((v) => (
            <button key={v.id} onClick={() => select(v.id)}>
              {v.name}
              {!v.active && " (inactive)"}
            </button>
          ))}
      </nav>
      <Form
        key={id + "-" + e?.revision}
        path="employees"
        label="Save employee"
        saved={select}
        values={(data) => ({
          ...Object.fromEntries(data),
          id,
          revision: e?.revision,
          role: Number(data.get("role")),
          active: data.has("active"),
          offices: data.getAll("offices").map(Number),
        })}
      >
        <label>
          Full name
          <input name="name" required defaultValue={e?.name} />
        </label>
        <label>
          Initials
          <input name="initials" required defaultValue={e?.initials} />
        </label>
        <label>
          Title
          <select name="title" defaultValue={e?.title}>
            {titles.map((t) => (
              <option key={t}>{t}</option>
            ))}
          </select>
        </label>
        <label>
          Email
          <input name="email" type="email" defaultValue={e?.email} />
        </label>
        <label>
          Phone
          <input name="phone" defaultValue={e?.phone} />
        </label>
        <label>
          OIDC subject
          <input name="subject" required readOnly={!!e && !user.Admin} defaultValue={e?.subject} />
        </label>
        <Pick
          name="role"
          label="Access role"
          value={e?.role}
          options={roles.filter((r) => r.active)}
        />
        <label>
          <input name="active" type="checkbox" defaultChecked={e?.active ?? true} />
          Active
        </label>
        <fieldset>
          <legend>Authorized offices</legend>
          {offices.map((o) => (
            <label key={o.id}>
              <input
                name="offices"
                type="checkbox"
                value={o.id}
                defaultChecked={e?.offices.includes(o.id)}
              />
              {o.name}
            </label>
          ))}
        </fieldset>
      </Form>
    </>
  );
}
function Company({ offices }: { offices: Office[] }) {
  const [company] = useRows<{ name: string; business: string; contact: string; revision: number }>(
    "company",
  );
  const [id, select] = useState(0);
  const office = offices.find((o) => o.id === id);
  return (
    <details>
      <summary>Company and offices</summary>
      {company && (
        <Form
          path="company"
          label="Save company"
          key={company.revision}
          values={(data) => ({ ...Object.fromEntries(data), revision: company.revision })}
        >
          <label>
            Company name
            <input name="name" required defaultValue={company.name} />
          </label>
          <label>
            Contact information
            <input name="contact" defaultValue={company.contact} />
          </label>
          <label>
            Business details
            <textarea name="business" defaultValue={company.business} />
          </label>
        </Form>
      )}
      <nav>
        <button onClick={() => select(0)}>New office</button>
        {offices.map((o) => (
          <button key={o.id} onClick={() => select(o.id)}>
            {o.name}
          </button>
        ))}
      </nav>
      <Form
        path="offices"
        label="Save office"
        key={id + "-" + office?.revision}
        saved={select}
        values={(data) => ({ ...Object.fromEntries(data), id, revision: office?.revision })}
      >
        <label>
          Office name
          <input name="name" required defaultValue={office?.name} />
        </label>
        <label>
          Address
          <input name="address" defaultValue={office?.address} />
        </label>
        <label>
          Time zone
          <input name="zone" required placeholder="America/New_York" defaultValue={office?.zone} />
        </label>
      </Form>
    </details>
  );
}
function HR() {
  const people = useRows<{ id: number; name: string }>("hr/staff");
  const records = useRows<{ id: number; recorded: string; name: string; note: string }>("hr");
  return (
    <details>
      <summary>HR records</summary>
      <Form
        path="hr"
        label="Add HR record"
        values={(data) => ({ ...Object.fromEntries(data), employee: Number(data.get("employee")) })}
      >
        <Pick name="employee" label="Employee" options={people} />
        <label>
          Date
          <input type="date" name="recorded" required />
        </label>
        <label>
          Record
          <textarea name="note" required />
        </label>
      </Form>
      {records.map((r) => (
        <article key={r.id}>
          {r.recorded} · {r.name}
          <p>{r.note}</p>
        </article>
      ))}
    </details>
  );
}
export function CompanyAdmin({ user }: { user: EmployeeAccess }) {
  const offices = useRows<Office>("offices");
  return (
    <>
      {allowed(user, "company") && <Company offices={offices} />}
      {allowed(user, "employees") && <Employees user={user} offices={offices} />}
      {allowed(user, "hr") && <HR />}
    </>
  );
}
