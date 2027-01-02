import { expect, test } from "vite-plus/test";
import { cents, decimal } from "./money";

test("USD amounts retain every cent through a proposal revision", () => {
  for (const amount of ["0.00", "0.01", "1.15", "19.99", "90071992547409.91"]) {
    expect(decimal(cents(amount))).toBe(amount);
  }
  expect(cents("30")).toBe(3000);
  expect(cents("4.2")).toBe(420);
});

test("rejects fractional cents, negative amounts and unsafe integers", () => {
  for (const amount of ["1.234", "-4", "2e3", "90071992547409.92", ""]) {
    expect(() => cents(amount)).toThrow();
  }
});
