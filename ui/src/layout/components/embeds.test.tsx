import { waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { mountSection } from "@/test/layout-corpus";

const mermaid = vi.hoisted(() => ({
  initialize: vi.fn(),
  render: vi.fn(() =>
    Promise.resolve({ svg: '<svg data-testid="drawn"><g></g></svg>' }),
  ),
}));
vi.mock("mermaid", () => ({ default: mermaid }));

/*
 * A diagram or a widget inside a component still draws (IMPL-0036 Phase
 * 6): the component places the pipeline's node, and that node is the
 * one that mounts MermaidBlock or WidgetBlock, wherever it is put.
 */
const FINDING = [
  "## Findings", // 1
  "",
  "### The queue backs up", // 3
  "",
  "```mermaid", // 5
  "flowchart LR",
  "  a --> b",
  "```",
  "",
  "```docz-scorecard", // 10
  "title: Readiness",
  "checks:",
  "  - id: C1",
  "    name: Signed",
  "    target: Every archive signed",
  "```",
].join("\n");

describe("a diagram and a widget inside a component", () => {
  it("draw inside a finding's card", async () => {
    const { container } = await mountSection(FINDING, {
      component: "findings",
      headings: [
        { depth: 2, text: "Findings", id: "findings", line: 1 },
        { depth: 3, text: "The queue backs up", id: "the-queue", line: 3 },
      ],
      facts: {
        findings: {
          findings: [
            {
              title: "The queue backs up",
              line: 3,
              lines: { start: 3, end: 16 },
            },
          ],
        },
      },
    });
    const card = container.querySelector("[data-finding]");
    expect(card).not.toBeNull();

    // The diagram is drawn by mermaid, in the card, on its fence's line.
    await waitFor(() => {
      expect(card?.querySelector(".mermaid-figure svg")).not.toBeNull();
    });
    expect(mermaid.render).toHaveBeenCalledTimes(1);
    expect(card?.querySelector(".mermaid-figure")).toHaveAttribute(
      "data-line",
      "5",
    );

    // The widget's chunk loads and it draws as a figure, not as YAML.
    await waitFor(() => {
      expect(
        card?.querySelector('figure.widget[data-widget="scorecard"]'),
      ).not.toBeNull();
    });
    expect(card?.querySelector("figure.widget")).toHaveTextContent("Readiness");
  });

  it("draw inside a phase's card", async () => {
    const markdown = [
      "### Phase 1: Build", // 1
      "",
      "```mermaid", // 3
      "flowchart LR",
      "  a --> b",
      "```",
      "",
      "- [ ] Do it.", // 8
    ].join("\n");
    mermaid.render.mockClear();
    const { container } = await mountSection(markdown, {
      component: "phases",
      headings: [{ depth: 3, text: "Phase 1: Build", id: "phase-1", line: 1 }],
      facts: {
        phases: {
          phases: [
            {
              token: "1",
              title: "Build",
              line: 1,
              lines: { start: 1, end: 8 },
              done: 0,
              total: 1,
              tasks: [
                { id: "1.1", state: "open", lines: { start: 8, end: 8 } },
              ],
              task_lists: [{ start: 8, end: 8 }],
              criteria: [],
            },
          ],
        },
      },
    });
    await waitFor(() => {
      expect(
        container.querySelector("[data-phase] .mermaid-figure svg"),
      ).not.toBeNull();
    });
  });
});
