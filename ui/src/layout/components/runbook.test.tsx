import { fireEvent, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { mountCorpus, sectionOf } from "@/test/layout-corpus";

import type { LayoutStep } from "@/api/__generated__/docz-api.schemas";

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(() => Promise.reject(new Error("jsdom"))),
  },
}));

/* A runbook's components over pkg/layout's goldens. */
describe("procedures", () => {
  it.each(["runbook/runbook-0001", "runbook/runbook-0001.orig"])(
    "%s: draws a card per procedure with its steps by id",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "procedures");
      const model = layout.sections.find((s) => s.component === "procedures");
      const procedures = model?.facts?.procedures?.procedures ?? [];
      const cards = [...section.querySelectorAll("[data-procedure]")];
      expect(cards.map((card) => card.getAttribute("data-procedure"))).toEqual(
        procedures.map((procedure) => procedure.token),
      );
      for (const [index, procedure] of procedures.entries()) {
        const card = cards[index] as HTMLElement;
        expect(within(card).getByRole("heading", { level: 3 })).toHaveAttribute(
          "data-line",
          String(procedure.line),
        );
        // Top-level steps are rows carrying their ids and anchors; a
        // step's own children stay inside it, as the document wrote them.
        const steps = [...card.querySelectorAll("li[data-step]")];
        expect(
          steps.map((step) => [
            step.getAttribute("data-step"),
            step.getAttribute("data-line"),
          ]),
        ).toEqual(
          [...procedure.steps, ...procedure.rollback].map((step) => [
            step.id,
            String(step.lines.start),
          ]),
        );
        const nested = (step: LayoutStep): LayoutStep[] =>
          step.children.flatMap((child) => [child, ...nested(child)]);
        for (const child of procedure.steps.flatMap(nested)) {
          expect(
            card.querySelector(`[data-line="${String(child.lines.start)}"]`),
          ).not.toBeNull();
        }
      }
    },
  );

  it("sets the rollback apart and draws the verification as boxes", async () => {
    const { container } = await mountCorpus("runbook/runbook-0001");
    const section = sectionOf(container, "procedures");
    const first = section.querySelector<HTMLElement>('[data-procedure="1"]');
    if (first === null) {
      throw new Error("the first procedure was not drawn");
    }
    const rollback = first.querySelector("[data-rollback]");
    expect(rollback).toHaveAttribute("id", "rollback");
    expect(rollback).toHaveTextContent("Rollback");
    expect(rollback?.querySelector('[data-step="1.R1"]')).toHaveAttribute(
      "id",
      "step-1-r1",
    );
    expect(rollback?.querySelector("h4")).toBeNull();
    const checks = first.querySelectorAll("li[data-check]");
    expect(checks.length).toBeGreaterThan(0);
    for (const box of within(first).getAllByRole("checkbox")) {
      expect(box).toHaveAttribute("aria-checked", "false");
      expect(box).toHaveAttribute("aria-readonly", "true");
    }
    // A step keeps its command, in the pipeline's own code block.
    expect(
      first.querySelector('[data-step="1.1"] .codeblock pre'),
    ).not.toBeNull();
  });

  it("keeps a legacy procedure whose steps are headings", async () => {
    const { container } = await mountCorpus("runbook/legacy-onboarding");
    const section = sectionOf(container, "procedures");
    const first = section.querySelector('[data-procedure="1"]');
    expect(first).toHaveTextContent("Step 1: Find the installation ID");
    expect(first).toHaveTextContent("Open the App's settings");
    expect(first?.querySelector("[data-rollback] [data-step]")).not.toBeNull();
  });
});

describe("scenarios", () => {
  it("draws a closed disclosure per scenario, its steps inside", async () => {
    const { container, layout } = await mountCorpus("runbook/runbook-0001");
    const section = sectionOf(container, "scenarios");
    const model = layout.sections.find((s) => s.component === "scenarios");
    const scenarios = model?.facts?.scenarios?.scenarios ?? [];
    const drawn = [...section.querySelectorAll("[data-scenario]")];
    expect(drawn.map((el) => el.getAttribute("id"))).toEqual(
      scenarios.map(
        (scenario) =>
          model?.headings.find((h) => h.line === scenario.line)?.id ?? null,
      ),
    );
    const first = drawn[0] as HTMLElement;
    const trigger = within(first).getByRole("button", {
      name: /A chart push fails with 403.*3 steps/,
    });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(first.querySelector("[data-step]")).toBeNull();

    fireEvent.click(trigger);
    expect(
      [...first.querySelectorAll("li[data-step]")].map((step) =>
        step.getAttribute("data-step"),
      ),
    ).toEqual(scenarios[0]?.steps.map((step) => step.id));
    // The alert and likely cause are the scenario's own paragraphs.
    expect(first).toHaveTextContent(/Likely cause/);
    expect(within(section).queryByRole("heading", { level: 3 })).toBeNull();
  });
});

describe("checklist", () => {
  it.each(["runbook/runbook-0001", "runbook/legacy-onboarding"])(
    "%s: draws the prerequisites as boxes nobody can tick",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "checklist");
      const model = layout.sections.find((s) => s.component === "checklist");
      const items = model?.facts?.checklist?.items ?? [];
      expect(
        [...section.querySelectorAll("li[data-check]")].map((item) =>
          Number(item.getAttribute("data-line")),
        ),
      ).toEqual(items);
      const boxes = within(section).getAllByRole("checkbox", {
        name: "Prerequisite",
      });
      expect(boxes).toHaveLength(items.length);
      for (const box of boxes) {
        expect(box).toHaveAttribute("aria-readonly", "true");
      }
    },
  );
});

describe("last-verified", () => {
  it.each(["runbook/runbook-0001", "runbook/legacy-onboarding"])(
    "%s: holds the record in a card under the section's heading",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "last-verified");
      const model = layout.sections.find(
        (s) => s.component === "last-verified",
      );
      const card = section.querySelector("[data-last-verified]");
      expect(card?.querySelector("table")).toHaveAttribute(
        "data-line",
        String(model?.facts?.last_verified?.line),
      );
      expect(card?.querySelector("h2")).toBeNull();
      expect(section.querySelector(":scope > h2")).toHaveAttribute(
        "id",
        model?.id,
      );
    },
  );
});
