import { useState } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { Accounting } from "./Billing";
import Work from "./Work";
import Company from "./Company";
import { getLoginUrl, getLogoutUrl, useSession, type EmployeeSession } from "./api.gen";
import Roles from "./Roles";
import "./App.css";

export default function App() {
  const session = useSession({ query: { retry: false, refetchInterval: 60000 } });
  if (session.isPending) return <main>Loading SurveyOS…</main>;
  if (session.data?.status !== 200 || session.error)
    return (
      <main>
        <h1>GeoNexa · SurveyOS</h1>
        <a href={getLoginUrl()}>Employee sign in</a>
      </main>
    );
  const employee = session.data.data;
  // Discard cached data and open records together when access changes.
  const access = JSON.stringify([
    employee.id,
    employee.privileged,
    [...employee.offices].sort((a, b) => a - b),
    [...employee.permissions].sort(),
  ]);
  return <Workspace key={access} employee={employee} />;
}

function Workspace({ employee }: { employee: EmployeeSession }) {
  const [client] = useState(() => new QueryClient());
  const can = (permission: string) =>
    employee.privileged || employee.permissions.includes(permission);
  const accounting = can("accounting") || can("invoicing") || can("payments");
  const company = can("employees") || can("company") || can("hr");
  return (
    <QueryClientProvider client={client}>
      <main>
        <header>
          <h1>SurveyOS</h1>
          <span>{employee.name}</span>
          <form action={getLogoutUrl()} method="post">
            <button type="submit">Sign out</button>
          </form>
        </header>
        <nav aria-label="Employee navigation">
          <a href="#work">Work board</a>
          {can("scheduling") && <a href="#schedule">Schedule</a>}
          {can("time") && <a href="#time">My time</a>}
          {can("leads") && <a href="#leads">Leads</a>}
          {can("clients") && <a href="#clients">Clients</a>}
          {accounting && <a href="#accounting">Accounting</a>}
          {company && <a href="#company">Company Admin</a>}
          {employee.privileged && <a href="#application">Application Admin</a>}
        </nav>
        <Work actor={employee} />
        {accounting && (
          <div id="accounting">
            <Accounting actor={employee} />
          </div>
        )}
        {company && (
          <div id="company">
            <Company actor={employee} />
          </div>
        )}
        {employee.privileged && (
          <div id="application">
            <Roles />
          </div>
        )}
      </main>
    </QueryClientProvider>
  );
}
