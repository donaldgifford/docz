import { describe, expect, it } from "vitest";

import { mountCorpus, sectionOf } from "@/test/layout-corpus";

/*
 * `scope` and `cards` over pkg/layout's goldens: the IMPL and design
 * grammar documents and a real one of each.
 */
describe.each([
  ["scope", "impl/grammar", "scope"],
  ["scope", "impl/api-impl-0004", "scope"],
  // Unmarked: the regions are inferred from the headings.
  ["scope", "impl/api-impl-0004.orig", "scope"],
  ["cards", "design/grammar", "cards"],
  ["cards", "design/api-design-0001", "cards"],
] as const)("%s in %s", (component, name, fact) => {
  it("draws the section's parts as cards, side by side", async () => {
    const { container, layout } = await mountCorpus(name);
    const section = sectionOf(container, component);
    const model = layout.sections.find((s) => s.component === component);
    const cards = model?.facts?.[fact]?.cards ?? [];
    expect(cards.length).toBeGreaterThan(1);

    const drawn = [...section.querySelectorAll("[data-card]")];
    expect(
      drawn.map((card) => [
        card.getAttribute("data-card"),
        card.getAttribute("data-variant"),
      ]),
    ).toEqual(cards.map((card) => [card.kind, card.variant]));
    // One grid holds them all.
    expect(new Set(drawn.map((card) => card.parentElement)).size).toBe(1);

    for (const [index, card] of cards.entries()) {
      const el = drawn[index];
      // The card takes its heading's anchor and shows the heading's own
      // text as its label; the heading itself is not drawn again.
      const heading = model?.headings.find((h) => h.line === card.heading);
      expect(el).toHaveAttribute("id", heading?.id);
      expect(el?.querySelector('[data-slot="card-title"]')).toHaveTextContent(
        heading?.text ?? card.label,
      );
      expect(el?.querySelector("h3")).toBeNull();
      // Its body is the pipeline's nodes, on the card's lines.
      const lines = [...(el?.querySelectorAll("[data-line]") ?? [])].map(
        (node) => Number(node.getAttribute("data-line")),
      );
      expect(lines.length).toBeGreaterThan(1);
      for (const line of lines) {
        expect(line).toBeGreaterThanOrEqual(card.lines.start);
        expect(line).toBeLessThanOrEqual(card.lines.end);
      }
    }
    // The section's own heading stays above the grid.
    expect(section.querySelector(":scope > h2")).not.toBeNull();
  });
});
