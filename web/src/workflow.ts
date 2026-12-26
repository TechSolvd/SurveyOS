import type { Project } from "./Work";

// Hold and archive preserve the last stage. Neither is a production stage.
export function nextStages(p: Pick<Project, "archived" | "held" | "stage">) {
  if (p.archived) return ["Restore"];
  if (p.held) return ["Resume", "Cancelled"];
  if (["Completed", "Cancelled"].includes(p.stage)) return ["Archive"];
  return [
    "Research",
    "Fieldwork",
    "Drafting",
    "Review",
    "Rework",
    "Delivery",
    "Hold",
    "Completed",
    "Cancelled",
  ].filter((stage) => stage !== p.stage);
}
