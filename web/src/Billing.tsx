import { Documents } from "./Documents";
import { useState } from "react";
import { Form, Choice, useRows, type User } from "./ui";
import type { Project } from "./Work";

type Payment = { id: number; paid: string; amount: string; reference: string; reason: string };
type Invoice = {
  id: number;
  revision: number;
  number: string;
  amount: string;
  due: string;
  issued: string;
  notes: string;
  received: string;
  outstanding: string;
  overdue: boolean;
  payments: Payment[];
};
type Account = { id: number; number: string; name: string; customer: string; invoices: Invoice[] };
export function financial(user: User) {
  return (
    user.Admin || user.Permissions.some((v) => ["accounting", "invoicing", "payments"].includes(v))
  );
}
function InvoiceEditor({ path, i }: { path: string; i?: Invoice }) {
  return (
    <Form
      path={path + "invoices"}
      initial={{ id: i?.id, revision: i?.revision }}
      label="Save invoice"
    >
      <label>
        Invoice number
        <input required name="number" defaultValue={i?.number} />
      </label>
      <label>
        USD amount
        <input name="amount" inputMode="decimal" required defaultValue={i?.amount} />
      </label>
      <label>
        Due date
        <input name="due" type="date" required defaultValue={i?.due} />
      </label>
      <label>
        Issue date (blank for draft)
        <input name="issued" type="date" defaultValue={i?.issued} />
      </label>
      <label>
        Notes
        <input name="notes" defaultValue={i?.notes} />
      </label>
    </Form>
  );
}
export function Billing({ user, project }: { user: User; project?: number }) {
  const accounts = useRows<Account>("billing");
  const [query, search] = useState("");
  const issue = user.Admin || user.Permissions.includes("invoicing");
  const pay = user.Admin || user.Permissions.includes("payments");
  return (
    <>
      {!project && (
        <label>
          Find account or invoice
          <input type="search" onChange={(e) => search(e.target.value.toLowerCase())} />
        </label>
      )}
      {accounts
        .filter((a) =>
          project
            ? a.id === project
            : [a.number, a.customer, a.name, ...(a.invoices ?? []).map((i) => i.number)]
                .join(" ")
                .toLowerCase()
                .includes(query),
        )
        .map((a) => {
          const path = "projects/" + a.id + "/";
          return (
            <details key={a.id} open={!!project}>
              <summary>
                {a.number} · {a.name} · {a.customer}
              </summary>
              <Documents path={path} user={user} billingOnly />
              {a.invoices?.map((i) => (
                <article key={i.id + "-" + i.revision}>
                  <h2>
                    {i.number} ·{" "}
                    {i.issued ? (i.overdue ? "Overdue" : "Issued " + i.issued) : "Draft"}
                  </h2>
                  <p>
                    ${i.amount} · Due {i.due} · Received ${i.received} · Outstanding $
                    {i.outstanding}
                  </p>
                  <p>{i.notes}</p>
                  {!i.issued && issue && <InvoiceEditor path={path} i={i} />}
                  {i.payments?.map((p) => (
                    <section key={p.id}>
                      <p>
                        {p.paid} · ${p.amount} · {p.reference} {p.reason && "Reversed: " + p.reason}
                      </p>
                      {pay && !p.reason && (
                        <details>
                          <summary>Reverse payment</summary>
                          <Form
                            path={path + "reversals"}
                            initial={{ payment: p.id }}
                            label="Reverse"
                          >
                            <label>
                              Reason
                              <input name="reason" required />
                            </label>
                          </Form>
                        </details>
                      )}
                    </section>
                  ))}
                  {pay && i.issued && Number(i.outstanding) > 0 && (
                    <Form
                      path={path + "payments"}
                      initial={{ invoice: i.id }}
                      label="Record payment"
                    >
                      <label>
                        Payment ($)
                        <input name="amount" inputMode="decimal" required />
                      </label>
                      <label>
                        Paid on
                        <input name="paid" required type="date" />
                      </label>
                      <label>
                        Reference
                        <input name="reference" />
                      </label>
                    </Form>
                  )}
                </article>
              ))}
              {issue && (
                <details>
                  <summary>New invoice</summary>
                  <InvoiceEditor path={path} />
                </details>
              )}
            </details>
          );
        })}
    </>
  );
}
export function Performance() {
  const [v] = useRows<Record<string, string>>("performance");
  if (!v) return null;
  return (
    <>
      <article>
        {v.active} active jobs · {v.points} points collected · {v.effort} hours recorded
      </article>
      <article>
        Proposal pipeline ${v.pipeline} · Accepted ${v.accepted}
      </article>
      <article>
        Issued ${v.invoiced} · Received ${v.received} · Outstanding ${v.outstanding}
      </article>
    </>
  );
}
export function Lifecycle({ p }: { p: Project }) {
  if (!p.started) return null;
  const options = p.archived
    ? ["Restore"]
    : p.held
      ? ["Resume", "Cancelled"]
      : ["Completed", "Cancelled"].includes(p.stage)
        ? ["Archive"]
        : [
            "Research",
            "Fieldwork",
            "Drafting",
            "Review",
            "Rework",
            "Delivery",
            "Hold",
            "Completed",
            "Cancelled",
          ].filter((s) => s !== p.stage);
  return (
    <Form
      key={p.revision}
      path={"projects/" + p.id + "/stage"}
      initial={{ revision: p.revision }}
      label="Update stage"
    >
      <Choice name="stage" label="Move to" options={options} />
    </Form>
  );
}
