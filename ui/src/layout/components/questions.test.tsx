import { fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { mountCorpus, sectionOf } from "@/test/layout-corpus";

/*
 * `questions` over pkg/layout's goldens: the ADR grammar document has
 * one resolved question and one open, and DESIGN-0014 twelve resolved.
 */
describe("questions", () => {
  it("draws a disclosure per question, open ones open", async () => {
    const { container } = await mountCorpus("adr/grammar");
    const section = sectionOf(container, "questions");
    expect(screen.getByTestId("questions-count")).toHaveTextContent(
      /1 open\s*1 resolved/,
    );

    const resolved = within(section).getByRole("button", {
      name: /1\. Where does the fallback heading table live\?\s*resolved · a/,
    });
    expect(resolved).toHaveAttribute("aria-expanded", "false");
    const open = within(section).getByRole("button", {
      name: /2\. Is an unmarked region a warning or an error\?/,
    });
    expect(open).toHaveAttribute("aria-expanded", "true");

    // The heading's anchor is the question's, and no heading is drawn
    // inside a button.
    expect(
      section.querySelector(
        "#\\31 -where-does-the-fallback-heading-table-live",
      ),
    ).toHaveAttribute("data-question", "1");
    expect(within(section).queryByRole("heading", { level: 3 })).toBeNull();
  });

  it("marks the options: recommended, and chosen once resolved", async () => {
    const { container } = await mountCorpus("adr/grammar");
    const section = sectionOf(container, "questions");
    // The open one's options are on the page.
    const open = section.querySelector('[data-question="2"]');
    expect(
      [...(open?.querySelectorAll("li[data-option]") ?? [])].map((li) => [
        li.getAttribute("data-option"),
        li.getAttribute("data-line"),
      ]),
    ).toEqual([
      ["a", "93"],
      ["b", "94"],
    ]);

    // A closed one's are not until it opens.
    const first = section.querySelector('[data-question="1"]');
    expect(first?.querySelector("li[data-option]")).toBeNull();
    fireEvent.click(
      within(section).getByRole("button", { name: /1\. Where does/ }),
    );
    const a = first?.querySelector('li[data-option="a"]');
    expect(a).toHaveAttribute("data-recommended");
    expect(a).toHaveAttribute("data-chosen");
    expect(a).toHaveTextContent(/recommended\s*chosen/);
    expect(first?.querySelector('li[data-option="b"]')).not.toHaveAttribute(
      "data-recommended",
    );
    // The resolution is a note holding the quote's own paragraph.
    const note = first?.querySelector("[data-resolution]");
    expect(note).toHaveAttribute("data-line", "88");
    expect(note?.querySelector("p")).toHaveTextContent(/Resolved 2026-09-20/);
    expect(note?.querySelector("blockquote")).toBeNull();
  });

  it("draws a real document's questions and keeps the intro as text", async () => {
    const { container, layout } = await mountCorpus("adr/docz-adr-0001");
    const section = sectionOf(container, "questions");
    const facts = layout.sections.find((s) => s.component === "questions");
    const questions = facts?.facts?.questions?.questions ?? [];
    expect(
      [...section.querySelectorAll("[data-question]")].map((el) =>
        el.getAttribute("data-resolved"),
      ),
    ).toEqual(questions.map((q) => q.resolved?.choice ?? null));
    expect(screen.getByTestId("questions-count")).toHaveTextContent(
      `0 open${String(questions.length)} resolved`,
    );
    // The blockquote above the first question is not inside one.
    const intro = section.querySelector(":scope > blockquote");
    expect(intro).toHaveTextContent(/Each question is numbered/);
  });
});
