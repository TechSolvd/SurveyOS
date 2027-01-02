import { useState } from "react";
import { useConfiguration, configureKinde, saveStorage, activate, type Provider } from "./api.gen";
import { textField } from "./lib/form";

export default function Configuration() {
  const { data, refetch } = useConfiguration();
  const [provider, setProvider] = useState<Provider>();
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading application settings…</p>;
  const { kinde, providers } = data.data;
  return (
    <>
      <p role="status">{message}</p>
      <details>
        <summary>Kinde authentication</summary>
        <p>{kinde.issuer}</p>
        <form
          onSubmit={async (event) => {
            event.preventDefault();
            const fields = new FormData(event.currentTarget);
            try {
              await configureKinde({
                ...kinde,
                secret: textField(fields, "secret"),
                client: textField(fields, "client"),
                hours: Number(fields.get("hours")),
                callback: textField(fields, "callback"),
              });
              location.reload();
            } catch {
              setMessage("Check Kinde configuration and the application encryption key.");
            }
          }}
        >
          <label>
            Client ID
            <input required name="client" defaultValue={kinde.client} />
          </label>
          <label>
            New client secret
            <input name="secret" type="password" autoComplete="new-password" />
          </label>
          <label>
            Callback URL
            <input type="url" name="callback" defaultValue={kinde.callback} required />
          </label>
          <label>
            Session hours
            <input name="hours" type="number" min="1" required defaultValue={kinde.hours} />
          </label>
          <p>Require employee MFA in Kinde. Saving ends all existing sessions.</p>
          <button>Save and sign out</button>
        </form>
      </details>
      <details>
        <summary>Private S3 document storage</summary>
        <p>
          Use a private bucket. Activating another provider changes new uploads only. Keep prior
          buckets and credentials available for existing files.
        </p>
        {providers.map((p) => (
          <div key={p.id}>
            {p.endpoint} / {p.bucket}{" "}
            {p.active ? (
              "· Active"
            ) : (
              <button
                onClick={async () => {
                  try {
                    await activate(p);
                    await refetch();
                    setMessage("Storage changed for new uploads.");
                  } catch {
                    setMessage("Cannot verify the bucket.");
                  }
                }}
              >
                Verify and activate
              </button>
            )}
            <button onClick={() => setProvider(p)}>Replace credentials</button>
          </div>
        ))}
        <button onClick={() => setProvider(undefined)}>New provider</button>
        <form
          key={provider?.id ?? 0}
          onSubmit={async (event) => {
            event.preventDefault();
            const form = event.currentTarget;
            const fields = new FormData(form);
            try {
              await saveStorage({
                id: provider?.id ?? 0,
                version: provider?.version ?? 0,
                active: false,
                endpoint: textField(fields, "endpoint"),
                region: textField(fields, "region"),
                bucket: textField(fields, "bucket"),
                access: textField(fields, "access"),
                secret: textField(fields, "secret"),
              });
              form.reset();
              setProvider(undefined);
              await refetch();
              setMessage("S3 connection verified and saved.");
            } catch {
              setMessage("Check the endpoint, private bucket, credentials and encryption key.");
            }
          }}
        >
          <label>
            HTTPS endpoint host
            <input
              name="endpoint"
              required
              readOnly={!!provider}
              defaultValue={provider?.endpoint}
            />
          </label>
          <label></label>
          <label>
            Region (optional)
            <input name="region" readOnly={!!provider} defaultValue={provider?.region} />
          </label>
          <label>
            Bucket
            <input name="bucket" required readOnly={!!provider} defaultValue={provider?.bucket} />
          </label>
          <label>
            Access key
            <input name="access" type="password" autoComplete="new-password" required />
          </label>
          <label>
            Secret key
            <input name="secret" type="password" autoComplete="new-password" required />
          </label>
          <button>Verify and save</button>
        </form>
      </details>
    </>
  );
}
