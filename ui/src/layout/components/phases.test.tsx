import { fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { mountCorpus, sectionOf } from "@/test/layout-corpus";

/*
 * `phases` over pkg/layout's goldens: `synthetic-skipped` holds every
 * task state, and `api-impl-0004` is a real plan of seven phases.
 */
describe("phases", () => {
  it("draws a card per phase with its count and bar", async () => {
    const { container, layout } = await mountCorpus("impl/synthetic-skipped");
    const section = sectionOf(container, "phases");
    const phases =
      layout.sections.find((s) => s.component === "phases")?.facts?.phases
        ?.phases ?? [];
    const cards = [...section.querySelectorAll("[data-phase]")];
    expect(cards.map((card) => card.getAttribute("data-phase"))).toEqual(
      phases.map((phase) => phase.token),
    );
    expect(
      cards.map((card) =>
        card.querySelector("[data-count]")?.getAttribute("data-count"),
      ),
    ).toEqual(phases.map((p) => `${String(p.done)}/${String(p.total)}`));
    expect(
      within(section).getByRole("progressbar", {
        name: "Abandon some work progress",
      }),
    ).toHaveAttribute("aria-valuenow", "67");
    expect(screen.getByTestId("phases-count")).toHaveTextContent(
      "0 of 2 phases complete · 2 of 6 tasks",
    );
  });

  it("keeps each phase's own heading, with the model's id", async () => {
    const { container } = await mountCorpus("impl/synthetic-skipped");
    const section = sectionOf(container, "phases");
    const heading = within(section).getByRole("heading", {
      level: 3,
      name: /Phase 1: Abandon some work/,
    });
    expect(heading).toHaveAttribute("id", "phase-1-abandon-some-work");
    expect(heading).toHaveAttribute("data-line", "23");
    // The section's own heading stays above the cards.
    const title = within(section).getByRole("heading", { level: 2 });
    expect(title.closest("[data-phase]")).toBeNull();
    // The lists stand in for "Tasks" and "Success Criteria".
    expect(within(section).queryByRole("heading", { level: 4 })).toBeNull();
    expect(section.querySelector("ul#tasks")).not.toBeNull();
    expect(section.querySelector("#success-criteria")).toHaveTextContent(
      "Success criteria",
    );
  });

  it("draws each task as a read-only box in its state", async () => {
    const { container, layout } = await mountCorpus("impl/synthetic-skipped");
    const section = sectionOf(container, "phases");
    const tasks =
      layout.sections
        .find((s) => s.component === "phases")
        ?.facts?.phases?.phases.flatMap((phase) => phase.tasks) ?? [];
    const rows = [...section.querySelectorAll("li[data-task]")];
    expect(
      rows.map((row) => [
        row.getAttribute("data-task"),
        row.getAttribute("data-state"),
        row.getAttribute("data-line"),
      ]),
    ).toEqual(
      tasks.map((task) => [task.id, task.state, String(task.lines.start)]),
    );
    const boxes = within(section).getAllByRole("checkbox");
    expect(boxes).toHaveLength(tasks.length);
    expect(boxes.map((box) => box.getAttribute("aria-checked"))).toEqual(
      tasks.map((task) => String(task.state === "done")),
    );
    for (const box of boxes) {
      expect(box).toHaveAttribute("aria-readonly", "true");
    }
    // The markdown's own boxes are gone; the text is the pipeline's.
    expect(
      section.querySelector("input[type=checkbox]:not([aria-hidden])"),
    ).toBeNull();
    const skipped = section.querySelector('li[data-task="1.2"]');
    expect(skipped?.querySelector("del")).toHaveTextContent(
      "Land the second parser",
    );
    expect(skipped).toHaveTextContent("skipped");
    expect(section.querySelector('li[data-task="2.1"]')).toHaveTextContent(
      /needs a release owner\s*deferred/,
    );
  });

  it("filters the tasks, and hides the criteria while it does", async () => {
    const { container } = await mountCorpus("impl/synthetic-skipped");
    const section = sectionOf(container, "phases");
    const states = () =>
      [...section.querySelectorAll("li[data-task]")].map((row) =>
        row.getAttribute("data-state"),
      );
    const filter = within(section).getByRole("tablist", {
      name: "Tasks shown",
    });

    fireEvent.click(within(filter).getByRole("tab", { name: "Done" }));
    expect(states()).toEqual(["done", "done"]);
    expect(section).toHaveTextContent("No done tasks in this phase.");
    expect(section.querySelector("#success-criteria")).toBeNull();

    fireEvent.click(within(filter).getByRole("tab", { name: "Open" }));
    expect(states()).not.toContain("done");
    expect(states()).toHaveLength(7);

    fireEvent.click(within(filter).getByRole("tab", { name: "All" }));
    expect(states()).toHaveLength(9);
    expect(section.querySelector("#success-criteria")).not.toBeNull();
  });

  it("draws a real plan with every task and no rule between cards", async () => {
    const { container, layout } = await mountCorpus("impl/api-impl-0004");
    const section = sectionOf(container, "phases");
    const facts = layout.sections.find((s) => s.component === "phases");
    const phases = facts?.facts?.phases?.phases ?? [];
    expect(section.querySelectorAll("[data-phase]")).toHaveLength(
      phases.length,
    );
    expect(section.querySelectorAll("li[data-task]")).toHaveLength(
      phases.reduce((sum, phase) => sum + phase.tasks.length, 0),
    );
    expect(section.querySelector("hr")).toBeNull();
    expect(screen.getByTestId("phases-count")).toHaveTextContent(
      `${String(phases.length)} of ${String(phases.length)} phases complete`,
    );
  });

  it("is text when the facts list no phase", async () => {
    const { container, layout } = await mountCorpus("impl/synthetic-skipped");
    const textSections = layout.sections.filter((s) => s.component === "text");
    expect(
      container.querySelectorAll('section[data-component="text"]'),
    ).toHaveLength(textSections.length);
  });
});
