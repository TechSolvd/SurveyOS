import { useState } from "react";
import { useRows } from "../api";
import { Form } from "../components/Form";

export type Role = {
  id: number;
  name: string;
  active: boolean;
  privileged: boolean;
  revision: number;
  permissions: string[];
};
type Identity = { issuer: string; client: string; revision: number };
type Storage = {
  id: number;
  endpoint: string;
  region: string;
  bucket: string;
  active: boolean;
  revision: number;
};

function Roles() {
  const roles = useRows<Role>("roles");
  const permissions = useRows<{ code: string }>("permissions");
  const [id, select] = useState(0);
  const role = roles.find((r) => r.id === id);
  return (
    <>
      <h2>Roles and permissions</h2>
      <nav>
        <button onClick={() => select(0)}>New role</button>
        {roles.map((r) => (
          <button key={r.id} aria-pressed={id === r.id} onClick={() => select(r.id)}>
            {r.name}
            {!r.active && " (inactive)"}
          </button>
        ))}
      </nav>
      {role?.privileged ? (
        <article>
          Full company and application access. Manage privileged assignments in Company Admin.
        </article>
      ) : (
        <Form
          key={id + "-" + role?.revision}
          path="roles"
          label="Save role"
          saved={select}
          values={(data) => ({
            id,
            revision: role?.revision,
            name: data.get("name"),
            active: data.has("active"),
            permissions: data.getAll("permissions"),
          })}
        >
          <label>
            Role name
            <input name="name" required defaultValue={role?.name} />
          </label>
          <label>
            <input name="active" type="checkbox" defaultChecked={role?.active ?? true} />
            Active
          </label>
          <fieldset>
            <legend>Permissions</legend>
            {permissions.map(({ code }) => (
              <label key={code}>
                <input
                  name="permissions"
                  value={code}
                  type="checkbox"
                  defaultChecked={role?.permissions.includes(code)}
                />
                {code.replace("_", " ")}
              </label>
            ))}
          </fieldset>
        </Form>
      )}
    </>
  );
}
function StorageSettings() {
  const providers = useRows<Storage>("storage");
  const [id, select] = useState(0);
  const provider = providers.find((p) => p.id === id);
  return (
    <details>
      <summary>Document storage</summary>
      <p>Existing versions remain in their original bucket.</p>
      <nav>
        <button onClick={() => select(0)}>New provider</button>
        {providers.map((p) => (
          <button key={p.id} onClick={() => select(p.id)}>
            {p.bucket}
            {p.active && " · Active"}
          </button>
        ))}
      </nav>
      <Form
        key={id + "-" + provider?.revision}
        path="storage"
        label="Validate and save"
        saved={select}
        values={(data) => ({
          ...Object.fromEntries(data),
          id,
          revision: provider?.revision,
          active: data.has("active") || provider?.active,
        })}
      >
        <label>
          S3 host
          <input name="endpoint" required readOnly={!!provider} defaultValue={provider?.endpoint} />
        </label>
        <label>
          Bucket
          <input name="bucket" required readOnly={!!provider} defaultValue={provider?.bucket} />
        </label>
        <label>
          Region
          <input name="region" readOnly={!!provider} defaultValue={provider?.region} />
        </label>
        <label>
          Access key
          <input name="access" required type="password" autoComplete="off" />
        </label>
        <label>
          Secret key
          <input name="secret" required type="password" autoComplete="new-password" />
        </label>
        <label>
          <input
            name="active"
            type="checkbox"
            disabled={provider?.active}
            defaultChecked={provider?.active}
          />
          Use for new uploads
        </label>
      </Form>
    </details>
  );
}
export function ApplicationAdmin() {
  const [identity] = useRows<Identity>("identity");
  return (
    <>
      <Roles />
      {identity && (
        <details>
          <summary>Employee sign-in</summary>
          <Form
            path="identity"
            label="Rotate credentials and revoke sessions"
            saved={() => location.reload()}
            values={(data) => ({ ...identity, ...Object.fromEntries(data) })}
          >
            <p>{identity.issuer} · MFA required</p>
            <label>
              Client ID
              <input name="client" required defaultValue={identity.client} />
            </label>
            <label>
              Client secret
              <input name="secret" type="password" required autoComplete="new-password" />
            </label>
          </Form>
        </details>
      )}
      <StorageSettings />
    </>
  );
}
