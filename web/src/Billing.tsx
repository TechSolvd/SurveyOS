import { getPerformanceQueryKey } from "./api.gen";
import { useQueryClient } from "@tanstack/react-query";
import { cents, decimal } from "./lib/money";
import { useBillingProjects, type EmployeeSession } from "./api.gen";
import { textField } from "./lib/form";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { billing, addInvoice, pay, reverse, issue } from "./api.gen";

function dollars(value: number) {
  return "$" + decimal(value);
}

export default function Billing({
  work,
  archived,
  invoices,
  payments,
}: {
  work: number;
  archived: boolean;
  invoices: boolean;
  payments: boolean;
}) {
  const cache = useQueryClient();
  const { data, refetch } = useQuery({
    queryKey: ["billing", work],
    queryFn: () => billing({ id: work }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading billing…</p>;
  const statement = data.data;
  async function saved(request: Promise<{ status: number }>, form?: HTMLFormElement) {
    try {
      const result = await request;
      if (result.status !== 204) throw new Error();
      setKey(crypto.randomUUID());
      form?.reset();
      await refetch();
      void cache.invalidateQueries({ queryKey: getPerformanceQueryKey() });
      setMessage("Recorded.");
    } catch {
      setMessage("Not recorded. Check the invoice, amount and balance.");
    }
  }
  return (
    <details>
      <summary>Billing</summary>
      <p role="status">{message}</p>
      {!archived && invoices && (
        <form
          onSubmit={(event) => {
            event.preventDefault();

            const form = new FormData(event.currentTarget);
            let amount: number;
            try {
              amount = cents(textField(form, "amount"));
            } catch {
              setMessage("Enter a valid dollar amount.");
              return;
            }
            void saved(
              addInvoice({
                work,
                key,
                number: textField(form, "number"),
                amount,
                due: textField(form, "due"),
              }),
              event.currentTarget,
            );
          }}
        >
          <label>
            Invoice number
            <input required name="number" />
          </label>
          <label>
            Amount (USD)
            <input required name="amount" pattern="[0-9]+([.][0-9]{1,2})?" />
          </label>
          <label>
            Due date
            <input required name="due" type="date" />
          </label>
          <button>Create draft</button>
        </form>
      )}
      {statement.invoices.map((i) => (
        <fieldset key={i.id}>
          <legend>
            {i.number} · {dollars(i.amount)}
          </legend>
          {i.issued ? (
            <p>
              Balance {dollars(i.amount - i.paid)} · Due {i.due}{" "}
              {i.paid < i.amount && new Date(i.due + "T23:59:59") < new Date() && "Overdue"}
            </p>
          ) : (
            <p>
              Draft{" "}
              {invoices && !archived && (
                <button onClick={() => saved(issue({ work, id: i.id }))}>Issue invoice</button>
              )}
            </p>
          )}
          {statement.payments
            .filter((p) => p.invoice === i.id)
            .map((p) => (
              <div key={p.id}>
                <p>
                  {new Date(p.date).toLocaleDateString()} · {dollars(p.amount)}{" "}
                  {p.reversed && "Reversed: " + p.reason}
                </p>
                {!archived && payments && !p.reversed && (
                  <form
                    onSubmit={(event) => {
                      event.preventDefault();

                      void saved(
                        reverse({
                          work,
                          id: p.id,
                          reason: textField(new FormData(event.currentTarget), "reason"),
                        }),
                        event.currentTarget,
                      );
                    }}
                  >
                    <label>
                      Reason
                      <input name="reason" required />
                    </label>
                    <button>Reverse payment</button>
                  </form>
                )}
              </div>
            ))}
          {!archived && payments && i.issued && i.paid < i.amount && (
            <form
              onSubmit={(event) => {
                event.preventDefault();
                let amount: number;
                try {
                  amount = cents(textField(new FormData(event.currentTarget), "amount"));
                } catch {
                  setMessage("Enter a valid dollar amount.");
                  return;
                }

                void saved(
                  pay({
                    work,
                    key,
                    invoice: i.id,
                    amount,
                  }),
                  event.currentTarget,
                );
              }}
            >
              <label>
                Payment (USD)
                <input required name="amount" pattern="[0-9]+([.][0-9]{1,2})?" />
              </label>
              <button>Record payment</button>
            </form>
          )}
        </fieldset>
      ))}
    </details>
  );
}

export function Accounting({ actor }: { actor: EmployeeSession }) {
  const { data } = useBillingProjects();
  const [id, setId] = useState(0);
  if (data?.status !== 200) return <p>Loading accounts…</p>;
  const projects = data.data.projects;
  const project = projects.find((p) => p.id === id);
  return (
    <details>
      <summary>Accounting</summary>
      <label>
        Project
        <select value={id} onChange={(e) => setId(Number(e.target.value))}>
          <option value={0}>Select work</option>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.number} · {p.name}
            </option>
          ))}
        </select>
      </label>
      {project && (
        <Billing
          key={id}
          work={id}
          archived={project.archived}
          invoices={actor.privileged || actor.permissions.includes("invoicing")}
          payments={actor.privileged || actor.permissions.includes("payments")}
        />
      )}
    </details>
  );
}
