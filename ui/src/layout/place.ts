import type {
  DocumentLayout,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock, TocEntry } from "@/markdown/processor";

/*
 * Where a rendered document's nodes go in its layout model (DESIGN-0032
 * §4). docz-api's model says which lines each section holds; the site's
 * own markdown render says which line each top-level node starts on.
 * This module joins the two and has no React in it.
 */

/** One section of the model with the rendered nodes that fall in it. */
export interface PlacedSection {
  section: LayoutSection;
  blocks: RenderedBlock[];
  /**
   * One of the section's own headings carries the section's id: its H2,
   * or its first heading when it has no H2. When false (a section with
   * no heading at all) the element around the section carries the id
   * instead, so the id is on the page exactly once either way.
   */
  titled: boolean;
}

/**
 * placeBlocks gives every block to the section whose lines hold its
 * start line. Sections are in document order and do not overlap, so a
 * block goes to the last section that starts at or before it: one that
 * sits between two sections (a rule between phases) stays with the
 * section above it, and one above the first section goes to the first.
 * No block is dropped, and a section with none keeps its place.
 */
export function placeBlocks(
  layout: DocumentLayout,
  blocks: readonly RenderedBlock[],
): PlacedSection[] {
  const placed: PlacedSection[] = layout.sections.map((section) => ({
    section,
    blocks: [],
    titled: section.headings.some((heading) => heading.id === section.id),
  }));
  let at = 0;
  for (const block of blocks) {
    while (
      at + 1 < placed.length &&
      (placed[at + 1]?.section.lines.start ?? Infinity) <= block.line
    ) {
      at += 1;
    }
    placed[at]?.blocks.push(block);
  }
  return placed;
}

/**
 * splitSummary takes the lead paragraph out of the body: the blocks on
 * the lines the model's header names as its summary, which the header
 * draws under the title so the body does not repeat them. With no
 * summary in the model everything is body.
 */
export function splitSummary(
  layout: DocumentLayout,
  blocks: readonly RenderedBlock[],
): { summary: RenderedBlock[]; body: RenderedBlock[] } {
  const lines = layout.header.summary;
  if (lines === undefined) {
    return { summary: [], body: [...blocks] };
  }
  const summary: RenderedBlock[] = [];
  const body: RenderedBlock[] = [];
  for (const block of blocks) {
    const lifted = block.line >= lines.start && block.line <= lines.end;
    (lifted ? summary : body).push(block);
  }
  return { summary, body };
}

/**
 * headingIds maps each heading's line to the model's id for it, which
 * the markdown pipeline sets in place of its own slug.
 */
export function headingIds(layout: DocumentLayout): Map<number, string> {
  return new Map(
    layout.sections.flatMap((section) =>
      section.headings.map((heading): [number, string] => [
        heading.line,
        heading.id,
      ]),
    ),
  );
}

/**
 * railEntries is "On this page" from the model: each section, and under
 * it its headings one level down. A section's entry is its id, which is
 * its H2's id when it has one.
 */
export function railEntries(layout: DocumentLayout): TocEntry[] {
  return layout.sections.flatMap((section): TocEntry[] => [
    { depth: 2, text: section.title, id: section.id },
    ...section.headings
      // A section with no H2 is named by its first heading, which is
      // then the section's own entry and not one under it.
      .filter((heading) => heading.depth === 3 && heading.id !== section.id)
      .map((heading): TocEntry => ({
        depth: 3,
        text: heading.text,
        id: heading.id,
      })),
  ]);
}
