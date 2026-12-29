import type { ReactNode } from "react";

import { SECTION_DRAWERS } from "@/layout/components/drawers";
import type { SectionDrawer } from "@/layout/components/parts";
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

/** The components the view knows, by the model's component name. */
export type SectionDrawers = Readonly<Partial<Record<string, SectionDrawer>>>;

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
