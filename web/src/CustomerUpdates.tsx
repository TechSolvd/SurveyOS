import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { updates, saveUpdate } from "./api.gen";
import { textField } from "./lib/form";

export default function CustomerUpdates({ work }: { work: number }) {
  const { data, refetch } = useQuery({
    queryKey: ["updates", work],
    queryFn: () => updates({ id: work }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [error, setError] = useState("");
  if (data?.status !== 200) return null;
  return (
    <details>
      <summary>Customer updates</summary>
      <p>Selections are for future client access. Nothing is published.</p>
      {data.data.updates.map((update) => (
        <div key={update.id}>
          <p>
            {new Date(update.recorded).toLocaleString()} · {update.status} · {update.message}
          </p>
          <button
            onClick={async () => {
              try {
                await saveUpdate({ ...update, visible: !update.visible });
                await refetch();
              } catch {
                setError("Cannot change visibility.");
              }
            }}
          >
            {update.visible ? "Make private" : "Select for future client view"}
          </button>
        </div>
      ))}
      <form
        onSubmit={async (event) => {
          event.preventDefault();
          const form = event.currentTarget;
          const fields = new FormData(form);
          try {
            await saveUpdate({
              work,
              key,
              id: 0,
              recorded: "",
              status: textField(fields, "status"),
              message: textField(fields, "message"),
              visible: false,
            });
            await refetch();
            setKey(crypto.randomUUID());
            form.reset();
            setError("");
          } catch {
            setError("Update not saved. Check project stage.");
          }
        }}
      >
        <label>
          Customer status
          <input required name="status" />
        </label>
        <label>
          Message
          <textarea name="message" />
        </label>
        <button>Save private update</button>
        <p role="alert">{error}</p>
      </form>
    </details>
  );
}
