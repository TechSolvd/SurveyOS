import { research, proposal, linkDocument } from "./api.gen";
import { shareDeliverable } from "./api.gen";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { documents, upload, download, type Project, type EmployeeSession } from "./api.gen";
import { textField } from "./lib/form";

export default function Documents({ job, actor }: { job: Project; actor: EmployeeSession }) {
  const { data, refetch } = useQuery({
    queryKey: ["documents", job.id],
    queryFn: () => documents({ id: job.id }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  const can = (p: string) => actor.privileged || actor.permissions.includes(p);
  const sources = useQuery({
    queryKey: ["research", job.id],
    queryFn: () => research({ id: job.id }),
    enabled: !!job.number && can("research"),
  });
  const proposals = useQuery({
    queryKey: ["proposal", job.id, job.version],
    queryFn: () => proposal({ id: job.id }),
    enabled: can("proposals"),
  });
  if (data?.status !== 200) return <p>Loading documents…</p>;
  return (
    <details>
      <summary>Documents</summary>
      <p role="status">{message}</p>
      {data.data.files.map((f) => (
        <div key={f.id}>
          {f.category} · {f.name} · v{f.version} · {new Date(f.uploaded).toLocaleString()}
          {data.data.links
            .filter((l) => l.document === f.id)
            .map((l) => (
              <p key={l.source + "-" + l.proposal}>
                {l.source
                  ? sources.data?.data.sources.find((s) => s.id === l.source)?.reference
                  : proposals.data?.data.proposals.find((p) => p.id === l.proposal)?.number}
              </p>
            ))}
          {job.stage !== "Archived" &&
            (f.category === "Research" || f.category === "Proposal evidence") && (
              <form
                onSubmit={async (event) => {
                  event.preventDefault();
                  const target = Number(new FormData(event.currentTarget).get("link"));
                  try {
                    await linkDocument({
                      work: job.id,
                      document: f.id,
                      source: f.category === "Research" ? target : 0,
                      proposal: f.category === "Proposal evidence" ? target : 0,
                    });
                    await refetch();
                    setMessage("Document linked.");
                  } catch {
                    setMessage("Check for an existing link.");
                  }
                }}
              >
                <label>
                  Link to
                  <select required name="link">
                    {f.category === "Research"
                      ? sources.data?.data.sources.map((s) => (
                          <option key={s.id} value={s.id}>
                            {s.reference}
                          </option>
                        ))
                      : proposals.data?.data.proposals.map((p) => (
                          <option key={p.id} value={p.id}>
                            {p.number}
                          </option>
                        ))}
                  </select>
                </label>
                <button>Link document</button>
              </form>
            )}
          {f.category === "Deliverable" && (
            <button
              onClick={async () => {
                try {
                  await shareDeliverable({ work: job.id, id: f.id, visible: !f.visible });
                  await refetch();
                } catch {
                  setMessage("Could not change selection.");
                }
              }}
            >
              {f.visible ? "Make private" : "Select for future client view"}
            </button>
          )}
          <button
            onClick={async () => {
              try {
                const result = await download({ id: f.id });
                if (result.status !== 200) throw new Error();
                const url = URL.createObjectURL(result.data);
                const link = document.createElement("a");
                link.href = url;
                link.download = f.name;
                link.click();
                URL.revokeObjectURL(url);
              } catch {
                setMessage("File unavailable.");
              }
            }}
          >
            Download
          </button>
        </div>
      ))}
      {job.stage !== "Archived" && (
        <form
          onSubmit={async (event) => {
            event.preventDefault();
            const form = event.currentTarget;
            const fields = new FormData(form);
            const file = fields.get("file");
            if (!(file instanceof File)) return;
            try {
              const result = await upload({
                key,
                work: job.id,
                file,
                category: textField(fields, "category"),
              });
              if (result.status !== 204) throw new Error();
              form.reset();
              setKey(crypto.randomUUID());
              await refetch();
              setMessage("File uploaded.");
            } catch {
              setMessage(
                "Upload failed. Check file type, size, access, scanner and storage settings.",
              );
            }
          }}
        >
          <label>
            Category
            <select name="category">
              {can("projects") && <option>Project</option>}
              {can("research") && <option>Research</option>}
              {can("proposals") && <option>Proposal evidence</option>}
              {(can("accounting") || can("invoicing")) && <option>Billing</option>}
              {can("projects") && <option>Deliverable</option>}
            </select>
          </label>
          <label>
            File (32 MiB maximum)
            <input type="file" name="file" accept=".pdf,.png,.jpg,.jpeg,.txt,.csv,.dwg" required />
          </label>
          <button>Upload</button>
        </form>
      )}
    </details>
  );
}
