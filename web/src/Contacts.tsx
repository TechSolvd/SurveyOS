import { saveClient, type Contact } from "./api.gen";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { account, addContact, attach, editSite, type Board, type Project } from "./api.gen";
import { textField } from "./lib/form";

export function Accounts({
  board,
  billing,
  refresh,
}: {
  board: Board;
  billing: boolean;
  refresh: () => void;
}) {
  const [client, setClient] = useState(0);
  const [edit, setEdit] = useState<Contact>();
  const { data, refetch } = useQuery({
    queryKey: ["account", client],
    queryFn: () => account({ client }),
    enabled: client !== 0,
  });
  const [message, setMessage] = useState("");
  const jobs = board.projects.filter((p) => p.site.client === client && p.number);
  return (
    <details id="clients">
      <summary>Clients and contacts</summary>
      <label>
        Client
        <select
          value={client}
          onChange={(e) => {
            setEdit(undefined);
            setClient(Number(e.target.value));
          }}
        >
          <option value={0}>Choose client</option>
          {board.clients.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name} · {board.offices.find((o) => o.id === c.office)?.name}
            </option>
          ))}
        </select>
      </label>
      <p role="status">{message}</p>
      {data?.status === 200 && (
        <div key={client}>
          <form
            key={data.data.version}
            onSubmit={async (event) => {
              event.preventDefault();
              const fields = new FormData(event.currentTarget);
              try {
                await saveClient({
                  id: client,
                  name: textField(fields, "name"),
                  company: fields.has("company"),
                  billing: textField(fields, "billing"),
                  version: data.data.version,
                });
                await refetch();
                refresh();
                setMessage("Client saved.");
              } catch {
                setMessage("Reload the client and check the name.");
              }
            }}
          >
            <label>
              Name
              <input name="name" defaultValue={data.data.name} required />
            </label>
            <label>
              <input type="checkbox" name="company" defaultChecked={data.data.company} /> Company
            </label>
            {billing && (
              <label>
                Billing information
                <textarea name="billing" defaultValue={data.data.billing} />
              </label>
            )}
            <button>Save client</button>
          </form>
          {data.data.contacts.map((c) => (
            <fieldset key={c.id}>
              <button onClick={() => setEdit(c)}>Edit contact</button>
              <legend>
                {c.name} {c.primary && "· Primary"} {c.accounting && "· Accounting"}{" "}
                {c.manager && "· Project manager"}
              </legend>
              <p>
                {c.email} · {c.phone}
              </p>
              {jobs.map((job) =>
                data.data.links.some((l) => l.contact === c.id && l.work === job.id) ? (
                  <p key={job.id}>
                    {job.number} · {job.site.name}
                  </p>
                ) : (
                  <button
                    key={job.id}
                    onClick={async () => {
                      try {
                        await attach({ contact: c.id, work: job.id });
                        await refetch();
                      } catch {
                        setMessage("Cannot assign contact to this project.");
                      }
                    }}
                  >
                    Assign to {job.number}
                  </button>
                ),
              )}
            </fieldset>
          ))}
          <form
            key={edit?.id ?? 0}
            onSubmit={async (event) => {
              event.preventDefault();
              const form = event.currentTarget;
              const fields = new FormData(form);
              try {
                await addContact({
                  id: edit?.id ?? 0,
                  version: edit?.version ?? 0,
                  client,
                  name: textField(fields, "name"),
                  phone: textField(fields, "phone"),
                  email: textField(fields, "email"),
                  primary: fields.has("primary"),
                  accounting: fields.has("accounting"),
                  manager: fields.has("manager"),
                });
                await refetch();
                form.reset();
                setEdit(undefined);
                setMessage("Contact saved.");
              } catch {
                setMessage("Check for duplicate or missing contact details.");
              }
            }}
          >
            {(["name", "email", "phone"] as const).map((k) => (
              <label key={k}>
                {k}
                <input name={k} defaultValue={edit?.[k]} />
              </label>
            ))}
            {(["primary", "manager", "accounting"] as const).map((k) => (
              <label key={k}>
                <input type="checkbox" name={k} defaultChecked={edit?.[k]} /> {k}
              </label>
            ))}
            <button>{edit ? "Save contact" : "Add contact"}</button>
          </form>
        </div>
      )}
    </details>
  );
}

export function SiteDetails({ job, refresh }: { job: Project; refresh: () => void }) {
  const [message, setMessage] = useState("");
  const fields = [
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
  ] as const;
  return (
    <details>
      <summary>Site information</summary>
      <form
        key={job.site.version}
        onSubmit={async (event) => {
          event.preventDefault();
          const values = new FormData(event.currentTarget);
          const site = { ...job.site };
          for (const key of fields) site[key] = textField(values, key);
          try {
            await editSite({ work: job.id, site });
            refresh();
            setMessage("Site updated.");
          } catch {
            setMessage("Check site information and project stage.");
          }
        }}
      >
        {fields.map((k) => (
          <label key={k}>
            {k}
            <input name={k} defaultValue={job.site[k]} />
          </label>
        ))}
        <button>Save site</button>
        <p role="status">{message}</p>
      </form>
    </details>
  );
}
