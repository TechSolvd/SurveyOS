import { useServices, saveService } from "./api.gen";
import { useCompany, saveCompany, addRecord, records, type Office } from "./api.gen";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { textField } from "./lib/form";
import { useState } from "react";
import { useStaff, saveEmployee, addOffice, type Employee, type EmployeeSession } from "./api.gen";

const empty: Employee = {
  id: 0,
  version: 0,
  name: "",
  subject: "",
  email: "",
  phone: "",
  title: "",
  initials: "",
  role: 0,
  active: true,
  offices: [],
};
const titles = ["IT", "Office Admin", "Researcher", "Survey Technician", "CAD Technician", "PLS"];

export default function Company({ actor }: { actor: EmployeeSession }) {
  const { data, refetch } = useStaff();

  const [office, setOffice] = useState<Office>();
  const cache = useQueryClient();
  const [person, setPerson] = useState(empty);
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading staff…</p>;
  const directory = data.data;
  return (
    <section>
      <h2>Company Admin</h2>
      {(actor.privileged || actor.permissions.includes("company")) && <CompanyDetails />}
      {(actor.privileged || actor.permissions.includes("company")) && <Services />}
      <p role="status">{message}</p>
      {(actor.privileged || actor.permissions.includes("company")) && (
        <details>
          <summary>Offices</summary>
          {directory.offices.map((o) => (
            <p key={o.id}>
              {o.name} · {o.zone} · {o.address}
              <button onClick={() => setOffice(o)}>Edit office</button>
            </p>
          ))}
          <form
            key={office?.id ?? 0}
            onSubmit={async (event) => {
              event.preventDefault();
              const form = event.currentTarget;
              const fields = new FormData(form);
              try {
                await addOffice({
                  id: office?.id ?? 0,
                  version: office?.version ?? 0,
                  name: textField(fields, "name"),
                  address: textField(fields, "address"),
                  zone: textField(fields, "zone"),
                });
                await cache.invalidateQueries();
                setOffice(undefined);
                form.reset();
                setMessage(office ? "Office updated." : "Office added.");
              } catch {
                setMessage("Check the office name and time zone.");
              }
            }}
          >
            <label>
              Office name <input name="name" defaultValue={office?.name} required />
            </label>
            <label>
              Address <input name="address" defaultValue={office?.address} />
            </label>
            <label>
              Time zone{" "}
              <input
                name="zone"
                defaultValue={office?.zone}
                placeholder="America/New_York"
                required
              />
            </label>
            <button>{office ? "Save office" : "Add office"}</button>
          </form>
        </details>
      )}
      {(actor.privileged ||
        actor.permissions.includes("hr") ||
        actor.permissions.includes("employees")) && (
        <details>
          <summary>Employees</summary>
          {person.id !== 0 && (actor.privileged || actor.permissions.includes("hr")) && (
            <Personnel key={person.id} employee={person.id} />
          )}
          <nav>
            {directory.employees.map((e) => (
              <button key={e.id} onClick={() => setPerson(e)}>
                {e.name}
                {!e.active && " (inactive)"}
              </button>
            ))}
            {(actor.privileged || actor.permissions.includes("employees")) && (
              <button onClick={() => setPerson(empty)}>New employee</button>
            )}
          </nav>
          {(actor.privileged || actor.permissions.includes("employees")) && (
            <form
              onSubmit={async (event) => {
                event.preventDefault();
                try {
                  await saveEmployee(person);
                  await refetch();
                  setPerson(empty);
                  setMessage("Employee saved.");
                } catch {
                  setMessage(
                    "Cannot save employee. Check identity, office and role. Keep an active SuperUser.",
                  );
                }
              }}
            >
              <div className="permissions">
                {(["name", "initials", "email", "phone", "subject"] as const).map((key) => (
                  <label key={key}>
                    {key === "subject" ? "Kinde user ID" : key}
                    <input
                      type={key === "email" ? "email" : "text"}
                      required={key !== "phone"}
                      readOnly={key === "subject" && person.id !== 0 && !actor.privileged}
                      value={person[key]}
                      onChange={(e) => setPerson({ ...person, [key]: e.target.value })}
                    />
                  </label>
                ))}
                <label>
                  Title{" "}
                  <select
                    required
                    value={person.title}
                    onChange={(e) => setPerson({ ...person, title: e.target.value })}
                  >
                    <option value="">Choose title</option>
                    {titles.map((title) => (
                      <option key={title}>{title}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Access{" "}
                  <select
                    required
                    value={person.role || ""}
                    onChange={(e) => setPerson({ ...person, role: Number(e.target.value) })}
                  >
                    <option value="">Choose role</option>
                    {directory.roles.map((r) => (
                      <option key={r.id} value={r.id}>
                        {r.name}
                      </option>
                    ))}
                  </select>
                </label>
              </div>
              <fieldset>
                <legend>Office access</legend>
                {directory.offices.map((o) => (
                  <label key={o.id}>
                    <input
                      type="checkbox"
                      checked={person.offices.includes(o.id)}
                      onChange={(e) =>
                        setPerson({
                          ...person,
                          offices: e.target.checked
                            ? [...person.offices, o.id]
                            : person.offices.filter((id) => id !== o.id),
                        })
                      }
                    />{" "}
                    {o.name}
                  </label>
                ))}
              </fieldset>
              <label>
                <input
                  type="checkbox"
                  checked={person.active}
                  onChange={(e) => setPerson({ ...person, active: e.target.checked })}
                />{" "}
                Active
              </label>
              <button>Save employee</button>
            </form>
          )}
        </details>
      )}
    </section>
  );
}
function CompanyDetails() {
  const { data, refetch } = useCompany();
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return null;
  const company = data.data;
  return (
    <details>
      <summary>Business information</summary>
      <form
        key={company.version}
        onSubmit={async (event) => {
          event.preventDefault();
          const fields = new FormData(event.currentTarget);
          const field = (key: string) => textField(fields, key);
          try {
            await saveCompany({
              version: company.version,
              name: field("name"),
              business: field("business"),
              address: field("address"),
              phone: field("phone"),
              email: field("email"),
            });
            await refetch();
            setMessage("Company saved.");
          } catch {
            setMessage("Unable to update company. Reload and retry.");
          }
        }}
      >
        {(["name", "business", "email", "phone", "address"] as const).map((k) => (
          <label key={k}>
            {k}
            <input name={k} defaultValue={company[k]} required={k === "name"} />
          </label>
        ))}
        <button>Save company</button>
        <p role="status">{message}</p>
      </form>
    </details>
  );
}

function Personnel({ employee }: { employee: number }) {
  const { data, refetch } = useQuery({
    queryKey: ["records", employee],
    queryFn: () => records({ employee }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [error, setError] = useState("");
  if (data?.status !== 200) return null;
  return (
    <details>
      <summary>HR records</summary>
      {data.data.records.map((r) => (
        <p key={r.recorded}>
          {new Date(r.recorded).toLocaleString()} · {r.author} · {r.note}
        </p>
      ))}
      <form
        onSubmit={async (event) => {
          event.preventDefault();
          const form = event.currentTarget;
          try {
            await addRecord({
              key,
              employee,
              recorded: "",
              author: "",
              note: textField(new FormData(form), "note"),
            });
            await refetch();
            form.reset();
            setKey(crypto.randomUUID());
            setError("");
          } catch {
            setError("Unable to save HR record.");
          }
        }}
      >
        <label>
          Personnel note
          <textarea name="note" required />
        </label>
        <button>Add record</button>
        <p role="alert">{error}</p>
      </form>
    </details>
  );
}

function Services() {
  const { data, refetch } = useServices();
  const [error, setError] = useState("");
  return (
    <details>
      <summary>Survey services</summary>
      {data?.data.services.map((s) => (
        <p key={s.id}>
          {s.name}{" "}
          <button
            onClick={async () => {
              try {
                await saveService({ ...s, active: !s.active });
                await refetch();
              } catch {
                setError("Reload services before retrying.");
              }
            }}
          >
            {s.active ? "Deactivate" : "Activate"}
          </button>
        </p>
      ))}
      <form
        onSubmit={async (event) => {
          event.preventDefault();
          const form = event.currentTarget;
          try {
            await saveService({ id: 0, name: textField(new FormData(form), "name"), active: true });
            form.reset();
            await refetch();
            setError("");
          } catch {
            setError("Check for a duplicate service.");
          }
        }}
      >
        <label>
          Service name
          <input name="name" required />
        </label>
        <button>Add service</button>
        <p role="alert">{error}</p>
      </form>
    </details>
  );
}
