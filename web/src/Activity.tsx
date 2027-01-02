import { unassign } from "./api.gen";
import { getDashboardQueryKey, getMyTimeQueryKey, getScheduleQueryKey } from "./api.gen";
import { TimeHistory } from "./Schedule";
import { useQueryClient } from "@tanstack/react-query";
import { shareVisit } from "./api.gen";
import { history } from "./api.gen";
import { textField } from "./lib/form";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  activity,
  assign,
  addTask,
  closeTask,
  addVisit,
  updateVisit,
  recordTime,
  type EmployeeSession,
  type Project,
  type TimeEntry,
} from "./api.gen";

export default function Activity({
  actor,
  job,
  zone,
}: {
  actor: EmployeeSession;
  job: Project;
  zone?: string;
}) {
  const work = job.id;
  const cache = useQueryClient();
  const events = useQuery({
    queryKey: ["history", work, job.version],
    queryFn: () => history({ id: work }),
  });
  const { data, refetch } = useQuery({
    queryKey: ["activity", work],
    queryFn: () => activity({ id: work }),
  });
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [message, setMessage] = useState("");
  const [edit, setEdit] = useState<TimeEntry>();
  if (data?.status !== 200) return <p>Loading activity…</p>;
  const { employees, assignments, tasks, visits, times } = data.data;
  const can = (permission: string) => actor.privileged || actor.permissions.includes(permission);
  const active = !["Hold", "Completed", "Cancelled", "Archived"].includes(job.stage);
  const name = (id: number) => employees.find((e) => e.id === id)?.name;
  const staff = (
    <label>
      Employee
      <select name="employee" required>
        {employees.map((e) => (
          <option key={e.id} value={e.id}>
            {e.name}
          </option>
        ))}
      </select>
    </label>
  );
  async function save(request: Promise<{ status: number }>, form?: HTMLFormElement) {
    try {
      if ((await request).status !== 204) throw new Error();
      form?.reset();
      setKey(crypto.randomUUID());
      await refetch();
      void cache.invalidateQueries({ queryKey: ["timeHistory", work] });
      void cache.invalidateQueries({ queryKey: getDashboardQueryKey() });
      void cache.invalidateQueries({ queryKey: getScheduleQueryKey() });
      void cache.invalidateQueries({ queryKey: getMyTimeQueryKey() });
      setMessage("Saved.");
      return true;
    } catch {
      setMessage("Could not save. Check the stage, crew availability and entry details.");
      return false;
    }
  }
  const clock = new Intl.DateTimeFormat(undefined, {
    timeZone: zone,
    dateStyle: "short",
    timeStyle: "short",
  });
  return (
    <>
      <details>
        <summary>Project history</summary>
        {events.data?.data.events.map((event) => (
          <p key={event.date}>
            {new Date(event.date).toLocaleString()} · {event.employee} · {event.stage}
          </p>
        ))}
      </details>
      <p role="status">{message}</p>
      <details>
        <summary>Assignments and tasks</summary>
        {assignments.map((a) => (
          <p key={a.employee + a.responsibility}>
            {a.responsibility} · {name(a.employee)}
            {active && <button onClick={() => save(unassign(a))}>Remove assignment</button>}
          </p>
        ))}
        {active && (
          <form
            onSubmit={(event) => {
              event.preventDefault();
              const fields = new FormData(event.currentTarget);
              void save(
                assign({
                  work,
                  employee: Number(fields.get("employee")),
                  responsibility: textField(fields, "role"),
                }),
                event.currentTarget,
              );
            }}
          >
            {staff}
            <label>
              Responsibility
              <select name="role">
                {["Project manager", "Researcher", "Field crew", "Drafter", "Checker"].map((r) => (
                  <option key={r}>{r}</option>
                ))}
              </select>
            </label>
            <button>Assign</button>
          </form>
        )}
        {tasks.map((t) => (
          <p key={t.id}>
            {t.description} · {name(t.employee)} · {t.due} · {t.status}
            {t.status === "Open" && (
              <>
                {active && (
                  <button onClick={() => save(closeTask({ work, id: t.id, status: "Complete" }))}>
                    Complete
                  </button>
                )}
                <button onClick={() => save(closeTask({ work, id: t.id, status: "Cancelled" }))}>
                  Cancel
                </button>
              </>
            )}
          </p>
        ))}
        {active && (
          <form
            onSubmit={(event) => {
              event.preventDefault();
              const fields = new FormData(event.currentTarget);
              void save(
                addTask({
                  work,
                  key,
                  id: 0,
                  status: "Open",
                  employee: Number(fields.get("employee")),
                  description: textField(fields, "description"),
                  due: textField(fields, "due"),
                }),
                event.currentTarget,
              );
            }}
          >
            {staff}
            <label>
              Task
              <input name="description" required />
            </label>
            <label>
              Due
              <input name="due" required type="date" />
            </label>
            <button>Add task</button>
          </form>
        )}
      </details>
      {can("scheduling") && (
        <details>
          <summary>Schedule · {zone}</summary>
          {visits.map((v) => (
            <div key={v.id}>
              {v.activity} · {v.names} · {clock.format(new Date(v.starts))} –{" "}
              {clock.format(new Date(v.ends))} · {v.status}
              <label>
                <input
                  type="checkbox"
                  checked={v.visible}
                  onChange={(e) => save(shareVisit({ work, id: v.id, visible: e.target.checked }))}
                />{" "}
                Selected for future client view
              </label>
              {["Confirmed", "Planned"].includes(v.status) &&
                ["Confirmed", "Complete", "Cancelled"]
                  .filter((status) => status !== v.status && (active || status === "Cancelled"))
                  .map((status) => (
                    <button
                      key={status}
                      onClick={() => save(updateVisit({ work, id: v.id, status }))}
                    >
                      {status}
                    </button>
                  ))}
            </div>
          ))}
          {active && (
            <form
              onSubmit={(event) => {
                event.preventDefault();
                const fields = new FormData(event.currentTarget);
                void save(
                  addVisit({
                    work,
                    key,
                    id: 0,
                    status: "Planned",
                    visible: false,
                    activity: textField(fields, "activity"),
                    starts: textField(fields, "starts"),
                    ends: textField(fields, "ends"),
                    names: "",
                    crew: fields.getAll("crew").map(Number),
                  }),
                  event.currentTarget,
                );
              }}
            >
              <label>
                Activity
                <input required name="activity" />
              </label>
              <label>
                Start
                <input name="starts" type="datetime-local" required />
              </label>
              <label>
                End
                <input name="ends" type="datetime-local" required />
              </label>
              {employees.map((e) => (
                <label key={e.id}>
                  <input type="checkbox" name="crew" value={e.id} /> {e.name}
                </label>
              ))}
              <button>Schedule</button>
            </form>
          )}
        </details>
      )}
      {can("time") && (
        <details>
          <summary>Time · {times.reduce((sum, t) => sum + t.minutes, 0)} minutes</summary>
          <TimeHistory work={work} />
          {times.map((t) => (
            <p key={t.id}>
              {t.day} · {name(t.employee)} · {t.activity} · {t.minutes} min ·{" "}
              {t.billable ? "Billable" : "Nonbillable"}{" "}
              {t.employee === actor.id && <button onClick={() => setEdit(t)}>Correct</button>}
            </p>
          ))}
          <form
            hidden={!active && !edit}
            key={edit?.id ?? 0}
            onSubmit={async (event) => {
              event.preventDefault();
              const fields = new FormData(event.currentTarget);
              if (
                await save(
                  recordTime({
                    work,
                    key,
                    id: edit?.id ?? 0,
                    employee: actor.id,
                    version: edit?.version ?? 0,
                    day: textField(fields, "day"),
                    activity: textField(fields, "activity"),
                    minutes: Number(fields.get("minutes")),
                    billable: fields.has("billable"),
                  }),
                  event.currentTarget,
                )
              )
                setEdit(undefined);
            }}
          >
            <label>
              Day
              <input type="date" name="day" required defaultValue={edit?.day} />
            </label>
            <label>
              Activity
              <select name="activity" defaultValue={edit?.activity}>
                {["Research", "Travel", "Fieldwork", "Drafting", "Review", "Administration"].map(
                  (a) => (
                    <option key={a}>{a}</option>
                  ),
                )}
              </select>
            </label>
            <label>
              Minutes
              <input
                type="number"
                min="1"
                max="1440"
                required
                name="minutes"
                defaultValue={edit?.minutes}
              />
            </label>
            <label>
              <input name="billable" type="checkbox" defaultChecked={edit?.billable} /> Billable
            </label>
            <button>{edit ? "Save correction" : "Record time"}</button>
          </form>
        </details>
      )}
    </>
  );
}
