import { cents, decimal } from "./lib/money";
import { useState } from "react";
import { useLeads, addLead, followUp, type Lead, type Office } from "./api.gen";
import { textField } from "./lib/form";

export default function Leads({
  offices,
  convert,
}: {
  offices: Office[];
  convert: (l: Lead) => void;
}) {
  const { data, refetch } = useLeads();
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading leads…</p>;
  const { leads, history } = data.data;
  return (
    <section>
      <h2 id="leads">Leads</h2>
      <p role="status">{message}</p>
      <details>
        <summary>New inquiry</summary>
        <form
          onSubmit={async (event) => {
            event.preventDefault();
            const form = event.currentTarget;
            const fields = new FormData(form);
            const field = (name: string) => textField(fields, name);
            try {
              await addLead({
                key,
                id: 0,
                work: 0,
                version: 0,
                status: "Inquiry",
                office: Number(field("office")),
                prospect: field("prospect"),
                email: field("email"),
                phone: field("phone"),
                source: field("source"),
                service: field("service"),
                property: field("property"),
                parcel: field("parcel"),
                estimate: field("estimate") ? String(cents(field("estimate"))) : "",
                notes: field("notes"),
                reminder: field("reminder"),
              });
              form.reset();
              setKey(crypto.randomUUID());
              await refetch();
              setMessage("Inquiry recorded.");
            } catch {
              setMessage("Check the inquiry details.");
            }
          }}
        >
          <label>
            Office
            <select name="office" required>
              {offices.map((o) => (
                <option key={o.id} value={o.id}>
                  {o.name}
                </option>
              ))}
            </select>
          </label>
          <div className="permissions">
            {["prospect", "email", "phone", "source", "service", "property", "parcel", "notes"].map(
              (field) => (
                <label key={field}>
                  {field}
                  <input name={field} required={field === "prospect"} />
                </label>
              ),
            )}
            <label>
              Estimate (USD)
              <input name="estimate" pattern="[0-9]+([.][0-9]{1,2})?" />
            </label>
            <label>
              Follow up
              <input type="date" name="reminder" />
            </label>
          </div>
          <button>Record inquiry</button>
        </form>
      </details>
      {leads.map((l) => (
        <details key={l.id}>
          <summary>
            {l.prospect} · {l.status} {l.reminder && "· Follow up " + l.reminder}
          </summary>
          <p>
            {l.email} {l.phone} · {l.service} · {l.property} {l.parcel} · {l.source}{" "}
            {l.estimate && "$" + decimal(Number(l.estimate))}
          </p>
          <p>{l.notes}</p>
          {history
            .filter((f) => f.lead === l.id)
            .map((f) => (
              <p key={f.date}>
                {new Date(f.date).toLocaleString()} · {f.employee} · {f.status} · {f.note}
              </p>
            ))}
          {l.status !== "Converted" && (
            <form
              key={l.version}
              onSubmit={async (event) => {
                event.preventDefault();
                const fields = new FormData(event.currentTarget);
                try {
                  await followUp({
                    lead: l.id,
                    version: l.version,
                    employee: "",
                    date: "",
                    status: textField(fields, "status"),
                    note: textField(fields, "note"),
                    reminder: textField(fields, "reminder"),
                  });
                  await refetch();
                  setMessage("Follow-up recorded.");
                } catch {
                  setMessage("Unable to record follow-up. Reload the inquiry.");
                }
              }}
            >
              <label>
                Status
                <select name="status" defaultValue={l.status}>
                  {["Inquiry", "Qualified", "Lost", "Archived"].map((s) => (
                    <option key={s}>{s}</option>
                  ))}
                </select>
              </label>
              <label>
                Note
                <input name="note" />
              </label>
              <label>
                Next follow-up
                <input type="date" name="reminder" defaultValue={l.reminder} />
              </label>
              <button>Save follow-up</button>
            </form>
          )}
          {l.status === "Qualified" && (
            <button onClick={() => convert(l)}>Use in site intake</button>
          )}
        </details>
      ))}
    </section>
  );
}
