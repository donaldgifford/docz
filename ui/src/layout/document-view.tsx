import type { ReactNode } from "react";

import { placeBlocks, type PlacedSection } from "@/layout/place";

import type { DocumentLayout } from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * A document drawn from its layout model (DESIGN-0032 §4): one
 * <section> per section of the model, in order, each holding the nodes
 * of the site's own markdown render that fall on its lines. The markup
 * inside a section is the pipeline's, so everything the sanitizer and
 * the prose rules hold for a markdown page holds here.
 */

/**
 * A drawer lays one section out as its component (IMPL-0036 Phase 6).
 * It returns undefined when the section's facts do not match its nodes,
 * and the view draws the section as text.
 */
export type SectionDrawer = (placed: PlacedSection) => ReactNode | undefined;

/** The components the view knows, by the model's component name. */
export type SectionDrawers = Readonly<Partial<Record<string, SectionDrawer>>>;

/** Phase 6 fills this; until then every section is text. */
export const SECTION_DRAWERS: SectionDrawers = {};

/** A section as the markdown pipeline rendered it, in document order. */
export function sectionText(placed: PlacedSection): ReactNode {
  return placed.blocks.map((block, index) => (
    // Blocks never reorder within a render, and two can share a line.
    <BlockNode key={index} block={block} />
  ));
}

function BlockNode({ block }: { block: RenderedBlock }) {
  return block.node;
}

export function DocumentView({
  layout,
  blocks,
  drawers = SECTION_DRAWERS,
}: {
  layout: DocumentLayout;
  blocks: readonly RenderedBlock[];
  drawers?: SectionDrawers;
}) {
  return (
    <article className="doc-prose" data-testid="document-view">
      {placeBlocks(layout, blocks).map((placed) => {
        const { section } = placed;
        const drawn = drawers[section.component]?.(placed);
        return (
          <section
            key={section.id}
            // The section's H2 carries its id; without one the section does.
            id={placed.titled ? undefined : section.id}
            data-section={section.id}
            data-component={drawn === undefined ? "text" : section.component}
          >
            {drawn ?? sectionText(placed)}
          </section>
        );
      })}
    </article>
  );
}
