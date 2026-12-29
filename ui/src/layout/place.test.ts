import { describe, expect, it } from "vitest";

import {
  headingIds,
  placeBlocks,
  railEntries,
  splitSummary,
} from "@/layout/place";
import { DEMO_LAYOUTS } from "@/mocks/fixtures";

import type { RenderedBlock } from "@/markdown/processor";
import type {
  DocumentLayout,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";

function section(
  id: string,
  start: number,
  end: number,
  headings: LayoutSection["headings"] = [
    { depth: 2, text: id, id, line: start },
  ],
): LayoutSection {
  return {
    id,
    title: id,
    kind: "",
    component: "text",
    lines: { start, end },
    regions: [],
    headings,
  };
}

function layoutOf(sections: LayoutSection[]): DocumentLayout {
  return {
    schema_version: 1,
    header: {
      eyebrow: "site · Design",
      title: "T",
      id: "DESIGN-0001",
      status: "Draft",
      author: "",
      created: "",
    },
    sections,
    inferred: false,
    problems: [],
  };
}

const block = (line: number): RenderedBlock => ({
  line,
  node: `b${String(line)}`,
  tag: "p",
  children: () => [],
  inner: () => null,
});

describe("placeBlocks", () => {
  const layout = layoutOf([
    section("a", 10, 19),
    section("b", 22, 30),
    section("c", 31, 40),
  ]);

  it("gives each block to the section whose lines hold it", () => {
    const placed = placeBlocks(layout, [10, 12, 22, 25, 31, 40].map(block));
    expect(placed.map((p) => p.blocks.map((b) => b.line))).toEqual([
      [10, 12],
      [22, 25],
      [31, 40],
    ]);
  });

  it("keeps a block between two sections with the one above", () => {
    const placed = placeBlocks(layout, [12, 20, 21, 22].map(block));
    expect(placed.map((p) => p.blocks.map((b) => b.line))).toEqual([
      [12, 20, 21],
      [22],
      [],
    ]);
  });

  it("gives a block above the first section to the first", () => {
    const placed = placeBlocks(layout, [3, 10].map(block));
    expect(placed[0]?.blocks.map((b) => b.line)).toEqual([3, 10]);
  });

  it("keeps a block below the last section with the last", () => {
    const placed = placeBlocks(layout, [45].map(block));
    expect(placed[2]?.blocks.map((b) => b.line)).toEqual([45]);
  });

  it("drops nothing and keeps the order", () => {
    const lines = [1, 5, 10, 11, 20, 22, 22, 30, 31, 39, 50];
    const placed = placeBlocks(layout, lines.map(block));
    expect(placed.flatMap((p) => p.blocks.map((b) => b.line))).toEqual(lines);
  });

  it("says whether one of a section's headings carries its id", () => {
    const placed = placeBlocks(
      layoutOf([
        section("intro", 1, 9, []),
        section("deep", 10, 19, [
          { depth: 3, text: "Deep", id: "deep", line: 10 },
        ]),
        section("a", 20, 29),
      ]),
      [],
    );
    expect(placed.map((p) => p.titled)).toEqual([false, true, true]);
  });

  it("has nothing to place in a document with no sections", () => {
    expect(placeBlocks(layoutOf([]), [block(1)])).toEqual([]);
  });
});

describe("railEntries", () => {
  it("carries no count: a section shows its own (IMPL-0036 question 4)", () => {
    const counted = section("phases", 1, 20);
    counted.count = { done: 3, total: 9 };
    // The entry is the section's title and nothing else, so the number
    // is never part of the link's name. design-system#72 asks for a
    // trailing slot on an outline item.
    expect(railEntries(layoutOf([counted]))).toEqual([
      { depth: 2, text: counted.title, id: "phases" },
    ]);
  });

  it("lists each section and its headings one level down", () => {
    const entries = railEntries(
      layoutOf([
        section("scope", 1, 20, [
          { depth: 2, text: "Scope", id: "scope", line: 1 },
          { depth: 3, text: "In Scope", id: "in-scope", line: 3 },
          { depth: 4, text: "Detail", id: "detail", line: 5 },
          { depth: 3, text: "Out of Scope", id: "out-of-scope", line: 9 },
        ]),
        section("risks", 21, 30),
      ]),
    );
    expect(entries).toEqual([
      { depth: 2, text: "scope", id: "scope" },
      { depth: 3, text: "In Scope", id: "in-scope" },
      { depth: 3, text: "Out of Scope", id: "out-of-scope" },
      { depth: 2, text: "risks", id: "risks" },
    ]);
  });

  it("does not list a section's naming heading under it again", () => {
    const entries = railEntries(
      layoutOf([
        section("phase-a", 1, 20, [
          { depth: 3, text: "Phase A", id: "phase-a", line: 1 },
          { depth: 3, text: "Tasks", id: "tasks", line: 5 },
        ]),
      ]),
    );
    expect(entries.map((entry) => [entry.depth, entry.id])).toEqual([
      [2, "phase-a"],
      [3, "tasks"],
    ]);
  });

  it.each(Object.entries(DEMO_LAYOUTS))(
    "has unique ids for %s",
    (_, layout) => {
      if (layout === undefined) {
        throw new Error("no layout");
      }
      const ids = railEntries(layout).map((entry) => entry.id);
      expect(ids.length).toBeGreaterThan(0);
      expect(new Set(ids).size).toBe(ids.length);
    },
  );
});

describe("splitSummary", () => {
  const blocks = [5, 7, 8, 12, 20].map(block);

  it("lifts the blocks on the summary's lines out of the body", () => {
    const layout = layoutOf([section("a", 1, 30)]);
    layout.header.summary = { start: 7, end: 9 };
    const { summary, body } = splitSummary(layout, blocks);
    expect(summary.map((b) => b.line)).toEqual([7, 8]);
    expect(body.map((b) => b.line)).toEqual([5, 12, 20]);
  });

  it("leaves everything in the body when the model names no summary", () => {
    const { summary, body } = splitSummary(
      layoutOf([section("a", 1, 30)]),
      blocks,
    );
    expect(summary).toEqual([]);
    expect(body).toEqual(blocks);
  });
});

describe("headingIds", () => {
  it("maps every heading's line to its id, across sections", () => {
    const ids = headingIds(
      layoutOf([
        section("a", 1, 9, [
          { depth: 2, text: "A", id: "a", line: 1 },
          { depth: 3, text: "Sub", id: "sub", line: 4 },
        ]),
        section("b", 10, 19),
      ]),
    );
    expect([...ids]).toEqual([
      [1, "a"],
      [4, "sub"],
      [10, "b"],
    ]);
  });
});
