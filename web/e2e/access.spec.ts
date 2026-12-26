import { expect, test, type Page } from "@playwright/test";

// The Go fixture seeds a different session for each role in PostgreSQL.
async function signIn(page: Page, role: string) {
  await page.context().addCookies([
    {
      url: process.env.TEST_ORIGIN!,
      name: "__Host-survey",
      value: process.env[role + "_SESSION"]!,
      secure: true,
      httpOnly: true,
    },
  ]);
  await page.goto("/");
  await expect(page.locator("#root")).not.toBeEmpty();
}

async function status(page: Page, path: string) {
  return page.evaluate(async (endpoint) => (await fetch("/api/v1/" + endpoint)).status, path);
}

test("an employee can create direct work but cannot see billing or administration", async ({
  page,
}) => {
  await signIn(page, "STAFF");
  for (const path of ["billing", "employees", "permissions", "storage"]) {
    expect(await status(page, path)).toBe(403);
  }
  const job = await page.evaluate(async () => {
    async function request<T>(path: string, data?: object) {
      const response = await fetch(
        "/api/v1/" + path,
        data
          ? {
              method: "POST",
              headers: {
                "Idempotency-Key": crypto.randomUUID(),
                "Content-Type": "application/json",
              },
              body: JSON.stringify(data),
            }
          : {},
      );
      if (!response.ok) throw new Error(path + " " + (await response.text()));
      return (await response.json()) as T;
    }
    const [office] = await request<{ id: number }[]>("offices");
    const client = await request("clients", {
      name: "River Group",
      kind: "Company",
      office: office.id,
    });
    const site = await request("sites", {
      name: "New subdivision",
      client,
      parcel: "A-101",
      service: "Boundary",
    });
    const id = await request("intake", { site, kind: "Direct" });
    return (await request<{ id: number; stage: string; parcel: string }[]>("projects")).find(
      (p: { id: number }) => p.id === id,
    );
  });
  expect(job?.stage).toBe("Research");
  expect(job?.parcel).toBe("A-101");
});

test("a company administrator manages employees without application access", async ({ page }) => {
  await signIn(page, "MANAGER");
  expect(await status(page, "employees")).toBe(200);
  expect(await status(page, "permissions")).toBe(403);
});

test("a SuperUser creates a role and sees its effective grants", async ({ page }) => {
  await signIn(page, "ADMIN");
  const role = await page.evaluate(async () => {
    const response = await fetch("/api/v1/roles", {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID(), "Content-Type": "application/json" },
      body: JSON.stringify({
        name: crypto.randomUUID(),
        active: true,
        permissions: ["accounting"],
      }),
    });
    const id = await response.json();
    const roles = (await (await fetch("/api/v1/roles")).json()) as {
      id: number;
      permissions: string[];
    }[];
    return roles.find((r: { id: number }) => r.id === id);
  });
  expect(role?.permissions).toEqual(["accounting"]);
});

test("company and application controls follow the signed-in role", async ({ page }) => {
  await signIn(page, "MANAGER");
  await page.getByRole("link", { name: "Company Admin" }).click();
  await expect(page.getByRole("button", { name: "Save employee" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Application Admin" })).toHaveCount(0);
});
test("SuperUser edits a role through Application Admin", async ({ page }) => {
  await signIn(page, "ADMIN");
  await page.getByRole("link", { name: "Application Admin" }).click();
  const name = "Accounts " + Date.now();
  await page.getByLabel("Role name").fill(name);
  await page.getByLabel("accounting", { exact: true }).check();
  await page.getByRole("button", { name: "Save role" }).click();
  await expect(page.getByRole("button", { name, exact: true })).toBeVisible();
  await expect(page.getByLabel("accounting", { exact: true })).toBeChecked();
});
