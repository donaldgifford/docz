import { cn } from "@donaldgifford/design-system/lib/utils";
import { Fragment, type ReactNode } from "react";

import type { PlacedSection } from "@/layout/place";

import type {
  LayoutLines,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * What every component of the document view is built from (IMPL-0036
 * Phase 6). A component reads its section's facts, which are lines, and
 * places the nodes the markdown pipeline rendered on those lines inside
 * the design system's parts. It never renders markdown and never copies
 * a node's text: what a reader sees in a card is the same sanitized node
 * the flat render would show, with its `data-line`.
 */

/**
 * A drawer lays one section out as its component. It returns undefined
 * when the section's facts do not match its nodes, and the view draws
 * the section as text.
 */
export type SectionDrawer = (placed: PlacedSection) => ReactNode | undefined;

/**
 * A component's box: out of the article's serif and measure and into
 * the chrome's face (tokens.css, `.doc-prose .doc-parts`).
 */
export function Parts({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return <div className={cn("doc-parts", className)}>{children}</div>;
}

/** Pipeline nodes set inside a part: lists keep their bullets, at its size. */
export function PartProse({
  children,
  className,
  line,
}: {
  children: ReactNode;
  className?: string;
  line?: number;
}) {
  return (
    <div className={cn("doc-part-prose", className)} data-line={line}>
      {children}
    </div>
  );
}

/** Blocks as the pipeline rendered them, in order. */
export function nodes(blocks: readonly RenderedBlock[]): ReactNode {
  return blocks.map((block, index) => (
    // Blocks never reorder within a render, and two can share a line.
    <Fragment key={index}>{block.node}</Fragment>
  ));
}

export function inLines(line: number, lines: LayoutLines): boolean {
  return line >= lines.start && line <= lines.end;
}

export function inAny(line: number, ranges: readonly LayoutLines[]): boolean {
  return ranges.some((lines) => inLines(line, lines));
}

export function isList(block: RenderedBlock): boolean {
  return block.tag === "ul" || block.tag === "ol";
}

export function isHeading(block: RenderedBlock): boolean {
  return /^h[1-6]$/.test(block.tag);
}

/** The model's id for the heading on a line, undefined when it lists none. */
export function headingId(
  section: LayoutSection,
  line: number,
): string | undefined {
  return section.headings.find((heading) => heading.line === line)?.id;
}

/**
 * The id of the first heading on any of the ranges: the anchor an
 * element takes when it stands in for that heading.
 */
export function headingIdIn(
  section: LayoutSection,
  ranges: readonly LayoutLines[],
): string | undefined {
  return section.headings.find((heading) => inAny(heading.line, ranges))?.id;
}

/** A run of a section's blocks: one item's, or text between items. */
export interface Run<T> {
  item?: T;
  blocks: RenderedBlock[];
}

/**
 * runs cuts a section's blocks at the items its facts list: each item
 * gets the blocks on its lines, and what is between two items, before
 * the first, or after the last is a run with no item. Order is the
 * document's and no block is dropped.
 */
export function runs<T extends { lines: LayoutLines }>(
  blocks: readonly RenderedBlock[],
  items: readonly T[],
): Run<T>[] {
  const out: Run<T>[] = [];
  for (const block of blocks) {
    const item = items.find((candidate) =>
      inLines(block.line, candidate.lines),
    );
    const last = out.at(-1);
    if (last?.item === item && last !== undefined) {
      last.blocks.push(block);
    } else {
      out.push(
        item === undefined ? { blocks: [block] } : { item, blocks: [block] },
      );
    }
  }
  return out;
}

/**
 * split takes the block on a line out of a run: an item's heading, which
 * the component places itself.
 */
export function split(
  blocks: readonly RenderedBlock[],
  line: number,
): { head: RenderedBlock | undefined; rest: RenderedBlock[] } {
  const head = blocks.find((block) => block.line === line && isHeading(block));
  return { head, rest: blocks.filter((block) => block !== head) };
}

/** Consecutive blocks that share a key, in order. */
export function groupBy<K>(
  blocks: readonly RenderedBlock[],
  keyOf: (block: RenderedBlock) => K,
): { key: K; blocks: RenderedBlock[] }[] {
  const out: { key: K; blocks: RenderedBlock[] }[] = [];
  for (const block of blocks) {
    const key = keyOf(block);
    const last = out.at(-1);
    if (last?.key === key) {
      last.blocks.push(block);
    } else {
      out.push({ key, blocks: [block] });
    }
  }
  return out;
}
