import { Storage } from "./Documents";
import { useState } from "react";
import { Checks, Choice, Form, Pick, useRows, type Option, type User } from "./ui";
type Role = Option & {
  revision: number;
  active: boolean;
  privileged: boolean;
  permissions: string[];
};
type Employee = Option & {
  revision: number;
  active: boolean;
  role: number;
  title: string;
  email: string;
  phone: string;
  subject: string;
  initials: string;
  offices: number[];
};
type Office = Option & { revision: number; address: string; zone: string };
const titles = ["IT", "Office Admin", "Researcher", "Survey Technician", "CAD Technician", "PLS"];

export function Application() {
  const roles = useRows<Role>("roles");
  const permissions = useRows<{ code: string }>("permissions");
  const [id, select] = useState(0);
  const role = roles.find((r) => r.id === id);
  const [identity] = useRows<{ issuer: string; client: string; revision: number }>("identity");
  return (
    <>
      <Storage />
      <h2>Roles and permissions</h2>
      <nav>
        <button onClick={() => select(0)}>New role</button>
        {roles.map((r) => (
          <button key={r.id} onClick={() => select(r.id)}>
            {r.name}
            {!r.active && " (inactive)"}
          </button>
        ))}
      </nav>
      {role?.privileged ? (
        <p>Full access to all company and application settings.</p>
      ) : (
        <Form path="roles" key={id + "-" + role?.revision} initial={role} done={select}>
          <label>
            Role name
            <input required name="name" defaultValue={role?.name} />
          </label>
          <label>
            <input type="checkbox" name="active" defaultChecked={role?.active ?? true} />
            Active
          </label>
          <fieldset>
            <legend>Permissions</legend>
            {permissions.map(({ code }) => (
              <label key={code}>
                <input
                  type="checkbox"
                  name="permissions"
                  data-list="string"
                  value={code}
                  defaultChecked={role?.permissions.includes(code)}
                />
                {code.replace("_", " ")}
              </label>
            ))}
          </fieldset>
        </Form>
      )}
      {identity && (
        <>
          <h2>Employee sign-in</h2>
          <Form
            path="identity"
            initial={identity}
            label="Rotate credentials and revoke sessions"
            done={() => location.reload()}
          >
            <p>{identity.issuer} · MFA required</p>
            <label>
              Client ID
              <input name="client" required defaultValue={identity.client} />
            </label>
            <label>
              Client secret
              <input type="password" autoComplete="new-password" name="secret" required />
            </label>
          </Form>
        </>
      )}
    </>
  );
}
export function Company({ user }: { user: User }) {
  const can = (code: string) => user.Admin || user.Permissions.includes(code);
  const [company] = useRows<{ name: string; contact: string; business: string; revision: number }>(
    "company",
    can("company"),
  );
  const offices = useRows<Office>("offices");
  const employees = useRows<Employee>("employees", can("employees"));
  const roles = useRows<Role>("roles", can("employees"));
  const staff = useRows("hr/staff", can("hr"));
  const records = useRows<{ id: number; name: string; recorded: string; note: string }>(
    "hr",
    can("hr"),
  );
  const [id, select] = useState(0);
  const [officeId, setOffice] = useState(0);
  const office = offices.find((o) => o.id === officeId);
  const e = employees.find((v) => v.id === id);
  return (
    <>
      {company && (
        <>
          <h2>Company information</h2>
          <Form path="company" key={company.revision} initial={company}>
            <label>
              Company name
              <input name="name" defaultValue={company.name} required />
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
          <h2>Office locations</h2>
          <nav>
            <button onClick={() => setOffice(0)}>New office</button>
            {offices.map((o) => (
              <button key={o.id} onClick={() => setOffice(o.id)}>
                {o.name}
              </button>
            ))}
          </nav>
          <Form
            path="offices"
            key={officeId + "-" + office?.revision}
            initial={office}
            done={setOffice}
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
              <input
                name="zone"
                required
                placeholder="America/New_York"
                defaultValue={office?.zone}
              />
            </label>
          </Form>
        </>
      )}
      {can("employees") && (
        <>
          <h2>Employees</h2>
          <nav>
            <button onClick={() => select(0)}>New employee</button>
            {employees
              .filter((v) => user.Admin || v.id !== user.ID)
              .map((v) => (
                <button key={v.id} onClick={() => select(v.id)}>
                  {v.name}
                </button>
              ))}
          </nav>
          <Form path="employees" key={id + "-" + e?.revision} initial={e} done={select}>
            <label>
              Full name
              <input name="name" required defaultValue={e?.name} />
            </label>
            <label>
              Initials
              <input name="initials" required defaultValue={e?.initials} />
            </label>
            <Choice name="title" label="Title" options={titles} value={e?.title} />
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
              <input
                name="subject"
                required
                readOnly={!!e && !user.Admin}
                defaultValue={e?.subject}
              />
            </label>
            <Pick
              name="role"
              label="Access role"
              options={roles.filter((r) => r.active)}
              value={e?.role}
            />
            <label>
              <input type="checkbox" name="active" defaultChecked={e?.active ?? true} />
              Active
            </label>
            <Checks name="offices" options={offices} values={e?.offices} />
          </Form>
        </>
      )}
      {can("hr") && (
        <>
          <h2>HR records</h2>
          <Form path="hr">
            <Pick name="employee" label="Employee" options={staff} />
            <label>
              Recorded
              <input name="recorded" type="date" required />
            </label>
            <label>
              Record
              <textarea name="note" required />
            </label>
          </Form>
          {records.map((v) => (
            <article key={v.id}>
              {v.recorded} · {v.name} · {v.note}
            </article>
          ))}
        </>
      )}
    </>
  );
}
