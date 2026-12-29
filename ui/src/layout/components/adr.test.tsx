import { describe, expect, it } from "vitest";

import { mountCorpus, mountSection, sectionOf } from "@/test/layout-corpus";

/*
 * An ADR's components over pkg/layout's goldens: `decision`,
 * `consequences`, and `alternatives`.
 */
describe("decision", () => {
  it.each(["adr/grammar", "adr/booty-adr-0003", "adr/docz-adr-0002"])(
    "%s: sets the decision's first block apart and keeps the rest text",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "decision");
      const model = layout.sections.find((s) => s.component === "decision");
      const notes = section.querySelectorAll("[data-decision]");
      expect(notes).toHaveLength(1);
      const lead = notes[0]?.querySelector("[data-line]");
      expect(Number(lead?.getAttribute("data-line"))).toBeLessThanOrEqual(
        model?.facts?.decision?.line ?? 0,
      );
      // The section's heading is above it, as text.
      expect(section.querySelector(":scope > h2")).not.toBeNull();
      expect(notes[0]?.querySelector("h2")).toBeNull();
    },
  );
});

describe("consequences", () => {
  it.each(["adr/grammar", "adr/booty-adr-0001", "adr/booty-adr-0001.orig"])(
    "%s: draws positive, negative, and neutral as cards",
    async (name) => {
      const { container } = await mountCorpus(name);
      const section = sectionOf(container, "consequences");
      expect(
        [...section.querySelectorAll("[data-card]")].map((card) => [
          card.getAttribute("data-card"),
          card.getAttribute("data-variant"),
          card.getAttribute("id"),
        ]),
      ).toEqual([
        ["positive", "ok", "positive"],
        ["negative", "bad", "negative"],
        ["neutral", "neutral", "neutral"],
      ]);
    },
  );
});

describe("alternatives", () => {
  it.each(["adr/grammar", "rfc/grammar", "adr/docz-adr-0002"])(
    "%s: draws each item of the list as a card",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "alternatives");
      const model = layout.sections.find((s) => s.component === "alternatives");
      const alternatives = model?.facts?.alternatives?.alternatives ?? [];
      expect(
        [...section.querySelectorAll("[data-alternative]")].map((card) =>
          Number(card.getAttribute("data-line")),
        ),
      ).toEqual(alternatives.map((a) => a.line));
      // The list is gone: its items are the cards' content.
      expect(section.querySelector("ul [data-alternative]")).toBeNull();
      expect(section.querySelector("[data-chosen]")).toBeNull();
    },
  );

  it("draws level-3 sections as cards, the chosen one marked", async () => {
    const markdown = [
      "## Alternatives", // 1
      "",
      "We weighed two.",
      "",
      "### Keep the queue", // 5
      "",
      "It works today.",
      "",
      "### Move to NATS (chosen)", // 9
      "",
      "It scales.",
      "",
      "- and is cheap",
    ].join("\n");
    const { container } = await mountSection(markdown, {
      component: "alternatives",
      headings: [
        { depth: 2, text: "Alternatives", id: "alternatives", line: 1 },
        { depth: 3, text: "Keep the queue", id: "keep-the-queue", line: 5 },
        { depth: 3, text: "Move to NATS", id: "move-to-nats", line: 9 },
      ],
      facts: {
        alternatives: {
          form: "sections",
          alternatives: [
            { line: 5, lines: { start: 5, end: 8 }, chosen: false },
            { line: 9, lines: { start: 9, end: 13 }, chosen: true },
          ],
        },
      },
    });
    const section = sectionOf(container, "alternatives");
    const cards = [...section.querySelectorAll("[data-alternative]")];
    expect(cards.map((card) => card.getAttribute("id"))).toEqual([
      "keep-the-queue",
      "move-to-nats",
    ]);
    expect(cards[0]).not.toHaveAttribute("data-chosen");
    expect(cards[1]).toHaveAttribute("data-chosen");
    expect(cards[1]).toHaveTextContent(/Move to NATS \(chosen\)\s*chosen/);
    expect(cards[1]?.querySelector("li")).toHaveTextContent("and is cheap");
    // Both share a grid, under the intro.
    expect(cards[0]?.parentElement).toBe(cards[1]?.parentElement);
    expect(section.querySelector(":scope > p")).toHaveTextContent(
      "We weighed two.",
    );
  });

  it("is text when no node is on the lines the facts name", async () => {
    const { container } = await mountSection("## Alternatives\n\nNone.", {
      component: "alternatives",
      facts: {
        alternatives: {
          form: "items",
          alternatives: [
            { line: 40, lines: { start: 40, end: 41 }, chosen: false },
          ],
        },
      },
    });
    expect(
      container.querySelector('section[data-component="text"]'),
    ).toHaveTextContent("None.");
  });
});
