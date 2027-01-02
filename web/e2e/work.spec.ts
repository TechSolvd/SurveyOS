import { expect, test } from "@playwright/test";

test("create a direct job, reverse a partial payment and accept a proposal", async ({
  page,
  context,
}) => {
  const session = process.env.TEST_SESSION;
  test.skip(!session, "Requires a synthetic SuperUser session in an empty test database");
  await context.addCookies([
    {
      name: "__Host-session",
      value: session!,
      url: "https://localhost:5173/",
      secure: true,
      httpOnly: true,
    },
  ]);
  await page.goto("/");
  await page.getByText("Offices", { exact: true }).click();
  await page.getByLabel("Office name").fill("East");
  await page.getByLabel("Time zone").fill("America/New_York");
  await page.getByRole("button", { name: "Add office" }).click();
  await expect(page.getByText("Office added.")).toBeVisible();
  await page.reload();
  await page.getByText("New client", { exact: true }).click();
  const client = page.locator("details").filter({ hasText: "New client" });
  await client.locator("[name=name]").fill("Synthetic client");
  await client.getByRole("button", { name: "Add client" }).click();
  await expect(page.getByText("Client added.")).toBeVisible();
  await page.getByText("New project or proposal").click();
  const intake = page.locator("details").filter({ hasText: "New project or proposal" });
  await intake.locator("[name=name]").fill("Test parcel");
  await intake.locator("[name=service]").fill("Boundary");
  await intake.locator("[name=parcel]").fill("SYNTH-1");
  await intake.getByRole("button", { name: "Create work" }).click();
  await page.getByRole("button", { name: /Test parcel/ }).click();
  await expect(page.locator("article")).toContainText("Research since");
  await expect(page.locator("article")).toContainText("SYNTH-1");
  const workspace = page.locator("article");
  await workspace
    .locator("summary")
    .filter({ hasText: /^Billing$/ })
    .click();
  await workspace.getByLabel("Invoice number").fill("INV-01");
  await workspace.getByLabel("Amount (USD)").fill("123.45");
  await workspace.getByLabel("Due date").fill("2027-02-01");
  await workspace.getByRole("button", { name: "Create draft" }).click();
  await workspace.getByRole("button", { name: "Issue invoice" }).click();
  await workspace.getByLabel("Payment (USD)").fill("20.05");
  await workspace.getByRole("button", { name: "Record payment" }).click();
  await expect(workspace).toContainText("Balance $103.40");
  await workspace.getByLabel("Reason").fill("Synthetic correction");
  await workspace.getByRole("button", { name: "Reverse payment" }).click();
  await expect(workspace).toContainText("Balance $123.45");
  await intake.locator("[name=type]").selectOption("proposal");
  await intake.locator("[name=name]").fill("Second parcel");
  await intake.locator("[name=service]").fill("Topo");
  await intake.locator("[name=parcel]").fill("SYNTH-2");
  await intake.getByRole("button", { name: "Create work" }).click();
  await page
    .locator("aside")
    .getByRole("button", { name: /Second parcel/ })
    .click();
  const original = await workspace.getByRole("heading").innerText();
  expect(original).toMatch(/^P-\d{2}0002/);
  await workspace.getByText("Proposals and change orders").click();
  await workspace.getByLabel("Fee (USD)").fill("199.99");
  await workspace.locator("select[name=status]").selectOption("Accepted");
  await workspace.getByLabel("Decision maker").fill("Synthetic client");
  await workspace.getByLabel("Decision date").fill("2026-12-20");
  await workspace.getByRole("textbox", { name: "Evidence" }).fill("Signed document");
  await workspace.getByRole("button", { name: "Save proposal" }).click();
  await expect(workspace.getByRole("heading")).toHaveText(original.slice(2));
  await expect(workspace).toContainText("Research since");
});

test("a session refresh clears work after office or project access changes", async ({ page }) => {
  await page.clock.install();
  await page.route("**/api/v1/**", (route) => route.fulfill({ status: 403 }));
  const employee = {
    id: 1,
    name: "Staff",
    privileged: false,
    permissions: ["projects"],
    offices: [1, 2],
  };
  await page.route("**/api/v1/session", (route) => route.fulfill({ json: employee }));
  await page.route("**/api/v1/work", (route) =>
    route.fulfill({
      json: {
        clients: [],
        offices: [],
        projects: employee.permissions.includes("projects")
          ? employee.offices.map((office) => ({
              id: office,
              number: String(office),
              stage: "Research",
              site: { office, name: "Parcel " + office },
            }))
          : [],
      },
    }),
  );
  await page.goto("/");
  const board = page.locator("aside");
  await expect(board).toContainText("Parcel 2");
  employee.offices = [1];
  await page.clock.fastForward(60000);
  await expect(board).not.toContainText("Parcel 2");
  await expect(board).toContainText("Parcel 1");
  employee.permissions = [];
  await page.clock.fastForward(60000);
  await expect(page.getByLabel("Search work")).toBeVisible();
  await expect(board).toBeEmpty();
});
