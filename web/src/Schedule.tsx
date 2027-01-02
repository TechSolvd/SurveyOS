import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  useSchedule,
  useMyTime,
  availability,
  timeHistory,
  type Office,
  type CrewOption,
} from "./api.gen";
import { textField } from "./lib/form";

export function Schedule({ offices }: { offices: Office[] }) {
  const { data } = useSchedule();
  const [crew, setCrew] = useState<CrewOption[]>([]);
  const [error, setError] = useState("");
  const [search, setSearch] = useState("");
  if (data?.status !== 200) return <p>Loading schedule…</p>;
  return (
    <details id="schedule">
      <summary>Schedule and crew availability</summary>
      <form
        onSubmit={async (event) => {
          event.preventDefault();
          const fields = new FormData(event.currentTarget);
          try {
            const response = await availability({
              office: Number(fields.get("office")),
              starts: textField(fields, "starts"),
              ends: textField(fields, "ends"),
            });
            setCrew(response.data.crew);
            setError("");
          } catch {
            setCrew([]);
            setError("Check the office and appointment times.");
          }
        }}
      >
        <label>
          Office
          <select name="office" required>
            {offices.map((o) => (
              <option key={o.id} value={o.id}>
                {o.name} · {o.zone}
              </option>
            ))}
          </select>
        </label>
        <label>
          Start
          <input name="starts" type="datetime-local" required />
        </label>
        <label>
          End
          <input name="ends" type="datetime-local" required />
        </label>
        <button>Check availability</button>
        <p role="alert">{error}</p>
        {crew.map((c) => (
          <p key={c.id}>
            {c.name} · {c.available ? "Available" : "Busy"}
          </p>
        ))}
      </form>
      <label>
        Filter appointments
        <input type="search" value={search} onChange={(e) => setSearch(e.target.value)} />
      </label>
      {data.data.visits
        .filter((v) =>
          [v.office, v.number, v.crew, v.activity]
            .join(" ")
            .toLowerCase()
            .includes(search.toLowerCase()),
        )
        .map((v) => {
          const clock = new Intl.DateTimeFormat(undefined, {
            timeZone: v.zone,
            dateStyle: "short",
            timeStyle: "short",
          });
          return (
            <p key={v.id}>
              {v.number} · {v.activity} · {v.status} · {v.crew}
              <br />
              {clock.format(new Date(v.starts))} – {clock.format(new Date(v.ends))} · {v.office} (
              {v.zone})
            </p>
          );
        })}
    </details>
  );
}

export function MyTime() {
  const { data } = useMyTime();
  const [start, setStart] = useState("");
  const [end, setEnd] = useState("");
  if (data?.status !== 200) return <p>Loading time…</p>;
  const entries = data.data.entries.filter(
    (t) => (!start || t.day >= start) && (!end || t.day <= end),
  );
  return (
    <details id="time">
      <summary>My time</summary>
      <label>
        From
        <input type="date" value={start} onChange={(e) => setStart(e.target.value)} />
      </label>
      <label>
        Through
        <input type="date" value={end} onChange={(e) => setEnd(e.target.value)} />
      </label>
      <p>
        Total {entries.reduce((sum, t) => sum + t.minutes, 0)} minutes · Billable{" "}
        {entries.reduce((sum, t) => (t.billable ? sum + t.minutes : sum), 0)} minutes
      </p>
      {entries.map((t) => (
        <p key={t.id}>
          {t.day} · {t.number} · {t.activity} · {t.minutes} min
        </p>
      ))}
    </details>
  );
}

export function TimeHistory({ work }: { work: number }) {
  const { data } = useQuery({
    queryKey: ["timeHistory", work],
    queryFn: () => timeHistory({ id: work }),
  });
  return (
    <details>
      <summary>Correction history</summary>
      {data?.data.history.map((t) => (
        <p key={t.id + "-" + t.version}>
          {t.day} · {t.activity} · {t.minutes} min ·{" "}
          {t.version === 0 ? "Original" : "Correction " + t.version}
        </p>
      ))}
    </details>
  );
}
