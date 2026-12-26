import { test, expect, type Page } from "@playwright/test";
async function signIn(page: Page, role: string) {
  await page
    .context()
    .addCookies([
      {
        url: process.env.TEST_ORIGIN!,
        name: "__Host-survey",
        value: process.env[role + "_SESSION"]!,
        secure: true,
        httpOnly: true,
      },
    ]);
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Dashboard" })).toBeVisible();
}
test("Employee creates a direct job from a parcel without an address", async ({ page }) => {
  await signIn(page, "STAFF");
  await expect(page.getByText("Company Admin")).toHaveCount(0);
  await page.getByText("Clients & intake").click();
  await page.getByRole("combobox", { name: "Office", exact: true }).selectOption({ index: 1 });
  await page.getByLabel("Client name").fill("River Group");
  await page.getByText("Save", { exact: true }).click();
  await page.getByLabel("Project name").fill("River subdivision");
  await page.getByLabel("Survey type or service").fill("Boundary");
  await page.getByLabel("Parcel ID").fill("A-101");
  await page
    .getByLabel("Project name")
    .locator("xpath=ancestor::form")
    .getByRole("button", { name: "Save" })
    .click();
  await page.getByText("Create work").click();
  await expect(page.getByText(/Boundary · Research/)).toBeVisible();
});
test("Company Admin manages employees without application settings", async ({ page }) => {
  await signIn(page, "MANAGER");
  await page.getByText("Company Admin").click();
  await expect(page.getByText("Application Admin")).toHaveCount(0);
  await expect(page.getByText("New employee")).toBeVisible();
});
test("SuperUser adds a role", async ({ page }) => {
  await signIn(page, "ADMIN");
  await page.getByText("Application Admin").click();
  await page.getByLabel("Role name").fill("Accounts " + Date.now());
  await page.getByLabel("accounting", { exact: true }).check();
  await page
    .getByLabel("Role name")
    .locator("xpath=ancestor::form")
    .getByRole("button", { name: "Save", exact: true })
    .click();
  await expect(page.getByRole("button", { name: /Accounts / }).first()).toBeVisible();
});
