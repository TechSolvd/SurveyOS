import { Billing, financial, Performance } from "./Billing";
import { Dashboard } from "./Schedule";
import { Board, Intake, Workspace } from "./Work";
import { Component, type ReactNode, useState } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { api, cache, useData, type User } from "./ui";
import { Company, Application } from "./Admin";
import "./style.css";

class Failure extends Component<{ children: ReactNode }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    return this.state.failed ? (
      <p>
        Unable to load this view. <a href="/">Reload</a>
      </p>
    ) : (
      this.props.children
    );
  }
}
function App() {
  const { data: user, error } = useData<User>("me");
  const [page, show] = useState("Dashboard");
  const [project, setProject] = useState(0);
  if (error)
    return (
      <main>
        <h1>SurveyOS</h1>
        <a href="/login">Sign in with Kinde</a>
      </main>
    );
  if (!user) return <main>Loading…</main>;
  const can = (code: string) => user.Admin || user.Permissions.includes(code);
  const pages: Record<string, ReactNode> = { Dashboard: <p>Welcome, {user.Name}</p> };
  function open(id: number) {
    setProject(id);
    show("Project");
    void api("projects/" + id + "/view", "{}").catch(() => {});
  }
  if (can("operations")) {
    pages.Dashboard = <Dashboard user={user} open={open} />;
    pages["Clients & intake"] = <Intake user={user} open={open} />;
    pages["Job board"] = <Board open={open} />;
    if (project) pages.Project = <Workspace key={project} id={project} user={user} />;
  }
  if (["company", "employees", "hr"].some(can)) pages["Company Admin"] = <Company user={user} />;
  if (financial(user)) pages.Billing = <Billing user={user} />;
  if (can("performance")) pages.Performance = <Performance />;
  if (user.Admin) pages["Application Admin"] = <Application />;
  return (
    <>
      <header>
        <strong>SurveyOS</strong>
        <nav>
          {Object.keys(pages).map((p) => (
            <button key={p} aria-current={p === page} onClick={() => show(p)}>
              {p}
            </button>
          ))}
        </nav>
        <button
          onClick={async () => {
            await api("logout", "{}");
            location.reload();
          }}
        >
          Sign out
        </button>
      </header>
      <main>
        <small>GEONEXA / EMPLOYEES</small>
        <h1>{page}</h1>
        <Failure key={page}>{pages[page]}</Failure>
      </main>
    </>
  );
}
createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={cache}>
    <App />
  </QueryClientProvider>,
);
