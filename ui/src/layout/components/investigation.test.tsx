import { within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { mountCorpus, sectionOf } from "@/test/layout-corpus";

/* An investigation's components over pkg/layout's goldens. */
describe("findings", () => {
  it.each(["investigation/grammar", "investigation/docz-inv-0001"])(
    "%s: draws a card per finding under its own heading",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "findings");
      const model = layout.sections.find((s) => s.component === "findings");
      const findings = model?.facts?.findings?.findings ?? [];
      const cards = [...section.querySelectorAll("[data-finding]")];
      expect(
        cards.map((card) => Number(card.getAttribute("data-finding"))),
      ).toEqual(findings.map((finding) => finding.line));
      for (const [index, finding] of findings.entries()) {
        const card = cards[index] as HTMLElement;
        const heading = within(card).getByRole("heading", { level: 3 });
        expect(heading).toHaveAttribute("data-line", String(finding.line));
        expect(heading).toHaveAttribute(
          "id",
          model?.headings.find((h) => h.line === finding.line)?.id,
        );
        for (const node of card.querySelectorAll("[data-line]")) {
          const line = Number(node.getAttribute("data-line"));
          expect(line).toBeGreaterThanOrEqual(finding.line);
          expect(line).toBeLessThanOrEqual(finding.lines.end);
        }
      }
      // The section's heading is no finding.
      expect(section.querySelector(":scope > h2")).not.toBeNull();
    },
  );
});

describe("verdict", () => {
  it.each([
    ["investigation/grammar", "yes", "yes"],
    ["investigation/no-trigger", "no", "no"],
    ["investigation/docz-inv-0001", "unknown", ""],
  ])("%s: sets the answer apart as %s", async (name, verdict, label) => {
    const { container, layout } = await mountCorpus(name);
    const section = sectionOf(container, "verdict");
    const model = layout.sections.find((s) => s.component === "verdict");
    const notes = section.querySelectorAll("[data-verdict]");
    expect(notes).toHaveLength(1);
    const note = notes[0] as HTMLElement;
    expect(note).toHaveAttribute("data-verdict", verdict);
    expect(note.querySelector('[data-slot="badge"]')?.textContent ?? "").toBe(
      label,
    );
    const answer = note.querySelector("[data-line]");
    expect(Number(answer?.getAttribute("data-line"))).toBeLessThanOrEqual(
      model?.facts?.verdict?.line ?? 0,
    );
    expect(answer?.tagName).not.toBe("H2");
  });
});
