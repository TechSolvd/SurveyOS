import { textField } from "./lib/form";
import { useState } from "react";
import { usePerformance, saveProgress, type Board, type Dashboard, type Progress } from "./api.gen";

export function Performance() {
  const { data } = usePerformance();
  if (data?.status !== 200) return <p>Loading performance…</p>;
  const report = data.data;
  const money = (amount: number) =>
    new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(amount / 100);
  return (
    <details>
      <summary>Business performance</summary>
      <p>
        {report.active} active projects · {(report.minutes / 60).toFixed(2)} hours recorded
      </p>
      <p>
        Proposed {money(report.pipeline)} · Accepted {money(report.accepted)}
      </p>
      <p>
        Invoiced {money(report.invoiced)} · Received {money(report.received)} · Outstanding{" "}
        {money(report.invoiced - report.received)}
      </p>
    </details>
  );
}

export function Overview({
  data,
  board,
  open,
}: {
  data: Dashboard;
  board: Board;
  open: (id: number) => void;
}) {
  const project = (id: number) => board.projects.find((p) => p.id === id);
  const link = (id: number) => (
    <button key={id} onClick={() => open(id)}>
      {project(id)?.number} {project(id)?.site.name}
    </button>
  );
  const active = board.projects.filter(
    (p) => !["Completed", "Cancelled", "Archived", "Proposal"].includes(p.stage),
  );
  return (
    <section>
      <h2>My work</h2>
      <p>
        {board.offices.map((o) => o.name).join(" · ")} · {active.length} active projects
      </p>
      <nav>{active.filter((p) => data.assigned.includes(p.id)).map((p) => link(p.id))}</nav>
      {data.tasks.map((t) => (
        <p key={t.id}>
          {link(t.work)} {t.description} · Due {t.due}{" "}
          {new Date(t.due + "T23:59:59") < new Date() && "Overdue"}
        </p>
      ))}
      {data.visits.map((v) => (
        <p key={v.id}>
          {link(v.work)} {v.activity} ·{" "}
          {new Date(v.starts).toLocaleString(undefined, {
            timeZone: board.offices.find((o) => o.id === project(v.work)?.site.office)?.zone,
          })}{" "}
          · {v.status}
        </p>
      ))}
      {data.progress
        .filter((p) => p.target && active.some((job) => job.id === p.work))
        .map((p) => (
          <p key={p.work}>
            {link(p.work)} Target {p.target} · {p.collectedPoints || "—"} of{" "}
            {p.estimatedPoints || "—"} points
          </p>
        ))}
      <details>
        <summary>Recently viewed</summary>
        <nav>{data.recent.map(link)}</nav>
      </details>
    </section>
  );
}

export function ProjectProgress({
  progress,
  refresh,
}: {
  progress: Progress;
  refresh: () => void;
}) {
  const [message, setMessage] = useState("");
  return (
    <details>
      <summary>Progress · {(progress.actual / 60).toFixed(2)} field hours</summary>
      <form
        onSubmit={async (event) => {
          event.preventDefault();
          const values = new FormData(event.currentTarget);
          const field = (key: string) => textField(values, key);
          try {
            await saveProgress({
              ...progress,
              estimatedMinutes: field("estimatedMinutes"),
              estimatedPoints: field("estimatedPoints"),
              collectedPoints: field("collectedPoints"),
              start: field("start"),
              completion: field("completion"),
              target: field("target"),
            });
            refresh();
            setMessage("Progress saved.");
          } catch {
            setMessage("Check dates, stage and estimates.");
          }
        }}
      >
        {(["estimatedMinutes", "estimatedPoints", "collectedPoints"] as const).map((key) => (
          <label key={key}>
            {key.replace(/[A-Z]/g, " $&")}
            <input type="number" min="0" defaultValue={progress[key]} name={key} />
          </label>
        ))}
        {(["start", "completion", "target"] as const).map((key) => (
          <label key={key}>
            {key} date
            <input type="date" defaultValue={progress[key]} name={key} />
          </label>
        ))}
        <button>Update progress</button>
        <p role="status">{message}</p>
      </form>
    </details>
  );
}
