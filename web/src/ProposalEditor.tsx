import { cents, decimal } from "./lib/money";
import { textField } from "./lib/form";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { type Proposal, changeOrder, proposal, saveProposal, type Project } from "./api.gen";

export default function ProposalEditor({ job, refresh }: { job: Project; refresh: () => void }) {
  const { data, refetch } = useQuery({
    queryKey: ["proposal", job.id, job.version],
    queryFn: () => proposal({ id: job.id }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [error, setError] = useState("");
  if (data?.status !== 200) return <p>Loading proposals…</p>;
  return (
    <details>
      <summary>Proposals and change orders</summary>
      {data.data.proposals.map((p) => (
        <Editor
          key={p.id + "-" + p.version}
          p={p}
          refresh={() => {
            void refetch();
            refresh();
          }}
        />
      ))}
      {job.number && (
        <button
          onClick={async () => {
            try {
              await changeOrder({ work: job.id, key });
              setKey(crypto.randomUUID());
              await refetch();
            } catch {
              setError("Cannot create a change order at this stage.");
            }
          }}
        >
          New change order
        </button>
      )}
      <p role="alert">{error}</p>
      <details>
        <summary>Revision history</summary>
        {data.data.revisions.map((p) => (
          <p key={p.id + "-" + p.version}>
            {p.number} · Revision {p.version} · {p.status} · {p.scope} · ${decimal(p.fee)} ·{" "}
            {p.decisionBy} {p.decisionDate} {p.evidence}
          </p>
        ))}
      </details>
    </details>
  );
}

function Editor({ p, refresh }: { p: Proposal; refresh: () => void }) {
  const [message, setMessage] = useState("");
  return (
    <form
      onSubmit={async (event) => {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        const value = (key: string) => textField(fields, key);
        try {
          const result = await saveProposal({
            ...p,
            status: value("status"),
            scope: value("scope"),
            exclusions: value("exclusions"),
            assumptions: value("assumptions"),
            fee: cents(value("fee")),
            deposit: value("deposit"),
            timeline: value("timeline"),
            notes: value("notes"),
            decisionBy: value("decisionBy"),
            decisionDate: value("decisionDate"),
            evidence: value("evidence"),
          });
          if (result.status !== 204) throw new Error();
          refresh();
        } catch {
          setMessage("Check the fee and customer decision details before saving.");
        }
      }}
    >
      <fieldset disabled={p.status === "Accepted" || p.status === "Rejected"}>
        <legend>{p.number}</legend>
        {(["scope", "exclusions", "assumptions", "deposit", "timeline", "notes"] as const).map(
          (field) => (
            <label key={field}>
              {field}
              <textarea name={field} defaultValue={p[field]} />
            </label>
          ),
        )}
        <label>
          Fee (USD)
          <input
            name="fee"
            required
            pattern="[0-9]+([.][0-9]{1,2})?"
            defaultValue={decimal(p.fee)}
          />
        </label>
        <label>
          Status
          <select name="status" defaultValue={p.status}>
            {["Draft", "Sent", "Accepted", "Rejected"].map((s) => (
              <option key={s}>{s}</option>
            ))}
          </select>
        </label>
        <label>
          Decision maker
          <input name="decisionBy" defaultValue={p.decisionBy} />
        </label>
        <label>
          Decision date
          <input type="date" name="decisionDate" defaultValue={p.decisionDate} />
        </label>
        <label>
          Evidence
          <input name="evidence" defaultValue={p.evidence} />
        </label>
        <button>Save proposal</button>
      </fieldset>
      <p role="status">{message}</p>
    </form>
  );
}
