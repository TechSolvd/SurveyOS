import { expect, test } from "vitest";
import { nextStages } from "./workflow";
test("held jobs can resume or be cancelled", () => {
  expect(nextStages({ held: true, archived: false, stage: "Research" })).toEqual([
    "Resume",
    "Cancelled",
  ]);
});
test("office work can skip fieldwork and return for corrections", () => {
  const stages = nextStages({ held: false, archived: false, stage: "Research" });
  expect(stages).toContain("Drafting");
  expect(stages).toContain("Rework");
  expect(stages).not.toContain("Archive");
});
test("restore keeps closed jobs out of production", () => {
  for (const stage of ["Completed", "Cancelled"]) {
    expect(nextStages({ held: false, archived: true, stage })).toEqual(["Restore"]);
    expect(nextStages({ held: false, archived: false, stage })).toEqual(["Archive"]);
  }
});
