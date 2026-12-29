import { render } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { preprocessDoczMarkdown } from "@/markdown/preprocess";
import { renderMarkdown } from "@/markdown/processor";

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(() => Promise.reject(new Error("jsdom"))),
  },
}));

const DOC = [
  "---", // 1
  "id: DESIGN-0001",
  "status: Draft",
  "---",
  "", // 5
  "# Title",
  "",
  "<!--toc:start-->",
  "- [Goals](#goals)",
  "<!--toc:end-->", // 10
  "",
  "## Goals",
  "",
  "Plain paragraph[^1].",
  "", // 15
  "```go",
  "func main() {}",
  "```",
  "",
  "| a | b |", // 20
  "| - | - |",
  "| 1 | 2 |",
  "",
  "- one",
  "- two", // 25
  "",
  "```mermaid",
  "flowchart TD",
  "  a --> b",
  "```", // 30
  "",
  "[^1]: A note.",
].join("\n");

// What the reader hands the pipeline: cuts blanked, lines kept.
function source(md: string): string {
  return preprocessDoczMarkdown(md, {
    stripLeadingH1: true,
    preserveLines: true,
  });
}

describe("renderMarkdown with lines", () => {
  it("returns the top-level nodes with their start lines", async () => {
    const { blocks } = await renderMarkdown(source(DOC), { lines: true });
    expect(blocks?.map((block) => block.line)).toEqual([
      12, // ## Goals
      14, // the paragraph
      16, // the code block, through its chrome
      20, // the table, through its scroller
      24, // the list
      27, // the diagram
      32, // the footnotes, at the first note's line
    ]);
  });

  it("stamps data-line outside the review mode", async () => {
    const { content } = await renderMarkdown(source(DOC), { lines: true });
    const { container } = render(<MemoryRouter>{content}</MemoryRouter>);
    expect(container.querySelector("h2")).toHaveAttribute("data-line", "12");
    expect(container.querySelector("table")).toHaveAttribute("data-line", "20");
    // No region is wrapped: that is the review mode's.
    expect(container.querySelector("[data-region]")).toBeNull();
  });

  it("draws each block as the whole render draws it", async () => {
    const { content, blocks } = await renderMarkdown(source(DOC), {
      lines: true,
    });
    const whole = render(<MemoryRouter>{content}</MemoryRouter>).container;
    const parts = render(
      <MemoryRouter>
        {blocks?.map((block, i) => (
          <div key={i} data-block>
            {block.node}
          </div>
        ))}
      </MemoryRouter>,
    ).container;
    // Whitespace between blocks is the whole tree's alone.
    const tight = (html: string) => html.replace(/\n(?=<)/g, "");
    const joined = [...parts.querySelectorAll("[data-block]")]
      .map((el) => el.innerHTML)
      .join("");
    expect(tight(joined)).toBe(tight(whole.innerHTML));
  });

  it("returns no blocks and stamps nothing without the option", async () => {
    const { content, blocks } = await renderMarkdown(source(DOC));
    expect(blocks).toBeUndefined();
    const { container } = render(<MemoryRouter>{content}</MemoryRouter>);
    expect(container.querySelector("[data-line]")).toBeNull();
  });

  it("strips a document's own data-line before stamping", async () => {
    const { content } = await renderMarkdown(
      '<p data-line="999">forged</p>\n',
      { lines: true },
    );
    const { container } = render(<MemoryRouter>{content}</MemoryRouter>);
    expect(container.querySelector("p")).toHaveAttribute("data-line", "1");
  });
});
