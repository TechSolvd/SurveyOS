import { useState } from "react";
import { Accounting } from "./Billing";
import Work from "./Work";
import Company from "./Company";
import { getLoginUrl, logout, useSession } from "./api.gen";
import Roles from "./Roles";
import "./App.css";

export default function App() {
  const session = useSession({ query: { retry: false, refetchInterval: 60000 } });
  const [error, setError] = useState("");
  if (session.isPending) return <main>Loading SurveyOS…</main>;
  if (session.data?.status !== 200 || session.error)
    return (
      <main>
        <h1>GeoNexa · SurveyOS</h1>
        <a href={getLoginUrl()}>Employee sign in</a>
      </main>
    );
  const employee = session.data.data;
  const can = (permission: string) =>
    employee.privileged || employee.permissions.includes(permission);
  const accounting = can("accounting") || can("invoicing") || can("payments");
  const company = can("employees") || can("company") || can("hr");
  return (
    <main>
      <header>
        <h1>SurveyOS</h1>
        <span>{employee.name}</span>
        <button
          onClick={async () => {
            try {
              const response = await logout();
              if (response.status !== 204) throw new Error();
              location.reload();
            } catch {
              setError("Sign-out failed. Please retry.");
            }
          }}
        >
          Sign out
        </button>
      </header>
      <p role="alert">{error}</p>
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
  );
}
