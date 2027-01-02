import { expect, test } from "@playwright/test";

test("the development proxy serves the Go health response", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator("#root")).not.toBeEmpty();

  const response = await page.evaluate(async () => {
    const res = await fetch("/health");
    return {
      status: res.status,
      type: res.headers.get("content-type"),
      body: await res.text(),
    };
  });
  expect(response).toEqual({ status: 200, type: "text/plain", body: "OK" });

  // Run the generated client in Chromium so Fetch uses the Vite origin.
  const result = await page.evaluate(async () => {
    const modulePath = "/src/api.gen.ts";
    const { health }: typeof import("../src/api.gen") = await import(modulePath);
    const { status, data, headers } = await health();
    return { status, data, type: headers.get("content-type") };
  });
  expect(result).toEqual({ status: 200, data: "OK", type: "text/plain" });
});
