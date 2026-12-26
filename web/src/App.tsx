import { Component, useState, useEffect, type ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { allowed, post, request, type EmployeeAccess } from "./api";
import { Button } from "./components/Button";
import { ApplicationAdmin } from "./pages/ApplicationAdmin";
import { CompanyAdmin } from "./pages/CompanyAdmin";
import "./App.css";

class ErrorView extends Component<{ children: ReactNode }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    if (this.state.failed)
      return (
        <article>
          Could not load this page. <a href="/">Return home</a>
        </article>
      );
    return this.props.children;
  }
}

export default function App() {
  const [route, setRoute] = useState(location.hash.slice(1));
  useEffect(() => {
    function navigate() {
      setRoute(location.hash.slice(1));
      window.scrollTo(0, 0);
    }
    window.addEventListener("hashchange", navigate);
    return () => window.removeEventListener("hashchange", navigate);
  }, []);
  const { data: user, error } = useQuery({
    queryKey: ["me"],
    queryFn: () => request<EmployeeAccess>("me"),
  });
  if (error)
    return (
      <main>
        <h1>SurveyOS</h1>
        <p>{error.message}</p>
        <Button asChild>
          <a href="/login">Sign in with Kinde</a>
        </Button>
      </main>
    );
  if (!user) return <main>Loading…</main>;
  const can = (permission: string) => allowed(user, permission);
  const pages: Record<string, ReactNode> = { Dashboard: <p>Welcome, {user.Name}</p> };
  if (["employees", "hr", "company"].some(can))
    pages["Company Admin"] = <CompanyAdmin user={user} />;
  if (user.Admin) pages["Application Admin"] = <ApplicationAdmin />;
  const page = Object.keys(pages).find((name) => encodeURIComponent(name) === route) ?? "Dashboard";
  return (
    <div className="shell">
      <aside>
        <strong>SurveyOS</strong>
        <nav>
          {Object.keys(pages).map((name) => (
            <a
              key={name}
              aria-current={name === page ? "page" : undefined}
              href={"#" + encodeURIComponent(name)}
            >
              {name}
            </a>
          ))}
        </nav>
        <button
          onClick={async () => {
            await post("logout", {});
            location.assign("/");
          }}
        >
          Sign out
        </button>
      </aside>
      <main>
        <header>
          <span>GeoNexa</span>
          <span>{user.Name}</span>
        </header>
        <h1>{page}</h1>
        <ErrorView key={route}>{pages[page]}</ErrorView>
      </main>
    </div>
  );
}
