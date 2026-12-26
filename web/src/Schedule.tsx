import { useState } from "react";
import { Checks, Choice, Form, Pick, useRows, type User, type Option } from "./ui";
import type { Project } from "./Work";
type Assignment = { project: number; employee: number; name: string; responsibility: string };
type Task = Assignment & {
  id: number;
  description: string;
  due: string;
  overdue: boolean;
  status: string;
};
type Visit = {
  project: number;
  id: number;
  activity: string;
  local_start: string;
  local_end: string;
  zone: string;
  crew: string[];
  location: string;
  status: string;
};
type Entry = {
  project: number;
  id: number;
  employee: number;
  name: string;
  activity: string;
  worked: string;
  hours: number;
  billable: boolean;
  notes: string;
};
type Reminder = Option & { reminder: string; status: string };
function TimeForm({ path, entry }: { path: string; entry?: Entry }) {
  return (
    <Form
      path={path + "time"}
      initial={{ replaces: entry?.id }}
      label={entry ? "Save correction" : "Record time"}
    >
      <label>
        Date worked
        <input required type="date" name="worked" defaultValue={entry?.worked} />
      </label>
      <Choice
        name="activity"
        label="Activity"
        value={entry?.activity}
        options={["Research", "Travel", "Fieldwork", "Drafting", "Review", "Administration"]}
      />
      <label>
        Hours
        <input name="hours" required inputMode="decimal" defaultValue={entry?.hours} />
      </label>
      <label>
        <input type="checkbox" name="billable" defaultChecked={entry?.billable} />
        Billable
      </label>
      <label>
        Notes
        <input name="notes" defaultValue={entry?.notes} />
      </label>
    </Form>
  );
}
function appointment(v: Visit) {
  return (
    <p>
      {v.local_start.replace("T", " ")} – {v.local_end.replace("T", " ")} ({v.zone}) · {v.activity}{" "}
      · {v.location} · {v.crew.join(", ")} · {v.status}
    </p>
  );
}
export function Schedule({ p, user }: { p: Project; user: User }) {
  const path = "projects/" + p.id + "/";
  const team = useRows<Option & { office: number }>("directory").filter(
    (e) => e.office === p.office,
  );
  const assigned = useRows<Assignment>("assignments").filter((a) => a.project === p.id);
  const tasks = useRows<Task>("tasks").filter((a) => a.project === p.id);
  const visits = useRows<Visit>("schedule").filter((a) => a.project === p.id);
  const entries = useRows<Entry>("time").filter((a) => a.project === p.id);
  const active =
    !p.archived && !p.held && !["Completed", "Cancelled", "Proposed", "Rejected"].includes(p.stage);
  const total = entries.reduce((sum, e) => sum + e.hours, 0);
  return (
    <>
      <details>
        <summary>Progress and deadlines</summary>
        <p>
          Target {p.deadline ?? "unset"} · Points {p.collected ?? "—"} / {p.points ?? "—"} · Field
          estimate {p.hours ?? "—"} h
        </p>
        {active && (
          <Form path={path + "progress"} key={p.revision} initial={{ revision: p.revision }}>
            <label>
              Target delivery
              <input name="deadline" type="date" defaultValue={p.deadline} />
            </label>
            <label>
              Estimated field hours
              <input name="hours" inputMode="decimal" data-nullable="true" defaultValue={p.hours} />
            </label>
            <label>
              Estimated points
              <input type="number" name="points" min="0" defaultValue={p.points} />
            </label>
            <label>
              Collected points
              <input type="number" name="collected" min="0" defaultValue={p.collected} />
            </label>
          </Form>
        )}
      </details>
      <details>
        <summary>Assignments and tasks</summary>
        {assigned.map((a) => (
          <Form
            key={a.employee + a.responsibility}
            path={path + "assignments"}
            label="Remove"
            initial={{ ...a, remove: true }}
          >
            <p>
              {a.name} · {a.responsibility}
            </p>
          </Form>
        ))}
        {active && (
          <Form path={path + "assignments"} label="Assign">
            <Pick name="employee" options={team} label="Employee" />
            <Choice
              name="responsibility"
              label="Responsibility"
              options={["Project manager", "Researcher", "Field crew", "Drafter", "Checker"]}
            />
          </Form>
        )}
        {tasks.map((t) => (
          <article key={t.id}>
            {t.name} · {t.description} · {t.due} · {t.status}
            {t.status === "Open" && (
              <Form path={path + "tasks"} initial={{ id: t.id }}>
                <Choice
                  name="status"
                  label="Resolve task"
                  options={p.held ? ["Cancelled"] : ["Completed", "Cancelled"]}
                />
              </Form>
            )}
          </article>
        ))}
        {active && (
          <Form path={path + "tasks"} label="Add task">
            <Pick name="employee" options={team} label="Assigned to" />
            <label>
              Task
              <input name="description" required />
            </label>
            <label>
              Due
              <input type="date" name="due" />
            </label>
          </Form>
        )}
      </details>
      <details>
        <summary>Appointments · {p.zone}</summary>
        {visits.map((v) => (
          <article key={v.id}>
            {appointment(v)}
            {["Planned", "Confirmed"].includes(v.status) && (
              <Form path={path + "schedule"} initial={{ id: v.id }}>
                <Choice
                  name="status"
                  label="Update appointment"
                  options={p.held ? ["Cancelled"] : ["Confirmed", "Completed", "Cancelled"]}
                />
              </Form>
            )}
          </article>
        ))}
        {active && (
          <Form path={path + "schedule"} label="Reserve crew">
            <label>
              Activity
              <input required name="activity" />
            </label>
            <label>
              Location
              <input name="location" />
            </label>
            <label>
              Starts
              <input required type="datetime-local" name="starts" />
            </label>
            <label>
              Ends
              <input required type="datetime-local" name="ends" />
            </label>
            <Checks name="crew" options={team} />
            <label>
              <input type="checkbox" name="visible" />
              Include in future customer schedule
            </label>
          </Form>
        )}
      </details>
      <details>
        <summary>
          {user.Admin || user.Permissions.includes("project_time") ? "Project" : "My"} time ·{" "}
          {total.toFixed(2)} h
        </summary>
        <p>
          Actual fieldwork{" "}
          {entries
            .filter((e) => e.activity === "Fieldwork")
            .reduce((sum, e) => sum + e.hours, 0)
            .toFixed(2)}{" "}
          h
        </p>
        {entries.map((e) => (
          <article key={e.id}>
            {e.worked} · {e.name} · {e.activity} · {e.hours} h ·{" "}
            {e.billable ? "Billable" : "Nonbillable"} · {e.notes}
            {e.employee === user.ID && (
              <details>
                <summary>Correct entry</summary>
                <TimeForm path={path} entry={e} />
              </details>
            )}
          </article>
        ))}
        {active && <TimeForm path={path} />}
      </details>
      <details>
        <summary>Customer updates</summary>
        <Form path={path + "updates"}>
          <label>
            Customer status
            <input name="status" />
          </label>
          <label>
            Message
            <textarea name="body" />
          </label>
          <label>
            <input type="checkbox" name="visible" />
            Include in future customer view
          </label>
        </Form>
      </details>
    </>
  );
}
export function Dashboard({ user, open }: { user: User; open: (id: number) => void }) {
  const [query, search] = useState("");
  const [office, filter] = useState(0);
  const offices = useRows("offices").filter((v) => user.Admin || user.Offices.includes(v.id));
  const projects = useRows<Project>("projects").filter(
    (p) =>
      (!office || p.office === office) &&
      [p.name, p.display, p.customer, p.stage]
        .join(" ")
        .toLowerCase()
        .includes(query.toLowerCase()),
  );
  const active = projects.filter(
    (p) => !p.archived && !["Proposed", "Rejected", "Completed", "Cancelled"].includes(p.stage),
  );
  const assigned = useRows<Assignment>("assignments").filter((a) => a.employee === user.ID);
  const tasks = useRows<Task>("tasks").filter(
    (t) => t.status === "Open" && projects.some((p) => p.id === t.project),
  );
  const visits = useRows<Visit>("schedule").filter(
    (v) => ["Planned", "Confirmed"].includes(v.status) && projects.some((p) => p.id === v.project),
  );
  const reminders = useRows<Reminder>("sites").filter((s) => s.reminder);
  function link(id: number) {
    const p = projects.find((p) => p.id === id);
    return (
      <button onClick={() => open(id)}>
        {p?.display} · {p?.name}
      </button>
    );
  }
  return (
    <>
      <label>
        Search projects
        <input type="search" onChange={(e) => search(e.target.value)} />
      </label>
      <label>
        Office
        <select onChange={(e) => filter(Number(e.target.value))}>
          <option value="">All authorized offices</option>
          {offices.map((o) => (
            <option key={o.id} value={o.id}>
              {o.name}
            </option>
          ))}
        </select>
      </label>
      <h2>My assignments</h2>
      <nav>
        {active
          .filter((p) => assigned.some((a) => a.project === p.id))
          .map((p) => (
            <span key={p.id}>{link(p.id)}</span>
          ))}
      </nav>
      <h2>Outstanding tasks · {tasks.filter((t) => t.overdue).length} overdue</h2>
      {tasks.map((t) => (
        <article key={t.id}>
          {link(t.project)} {t.description} · {t.name} · {t.overdue && "Overdue "}
          {t.due}
        </article>
      ))}
      <h2>Fieldwork and appointments</h2>
      {visits.map((v) => (
        <article key={v.id}>
          {link(v.project)}
          {appointment(v)}
        </article>
      ))}
      <h2>Follow-ups</h2>
      {reminders.map((s) => (
        <p key={s.id}>
          {s.reminder} · {s.name} · {s.status}
        </p>
      ))}
      <h2>Recently viewed</h2>
      <nav>
        {projects
          .filter((p) => p.viewed)
          .sort((a, b) => b.viewed.localeCompare(a.viewed))
          .slice(0, 6)
          .map((p) => (
            <span key={p.id}>{link(p.id)}</span>
          ))}
      </nav>
      <h2>Active projects · {active.length}</h2>
      {active.map((p) => (
        <article key={p.id}>
          {link(p.id)} {p.held ? "Hold" : p.stage} · {p.collected ?? "—"} / {p.points ?? "—"} points
          · Target {p.deadline ?? "unset"}
        </article>
      ))}
    </>
  );
}
