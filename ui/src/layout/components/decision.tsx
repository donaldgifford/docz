import { Alert } from "@donaldgifford/design-system/components/alert";
import { Fragment } from "react";

import {
  isHeading,
  PartProse,
  Parts,
  type SectionDrawer,
} from "@/layout/components/parts";

/*
 * `decision`: an ADR's decision. Its first block, the sentence that
 * says what was decided, is set apart in a note; the reasoning under it
 * stays text.
 */
export const drawDecision: SectionDrawer = ({ section, blocks }) => {
  const line = section.facts?.decision?.line;
  if (line === undefined) {
    return undefined;
  }
  // The model finds the line without a parser, so it can name a line
  // inside the block: the block is the last one starting at or above it.
  const lead = blocks
    .filter((block) => block.line <= line && !isHeading(block))
    .at(-1);
  if (lead === undefined || lead.line < section.lines.start) {
    return undefined;
  }
  return blocks.map((block, index) =>
    block === lead ? (
      <Parts key={index}>
        <Alert role="note" variant="info" data-decision="">
          <PartProse>{block.node}</PartProse>
        </Alert>
      </Parts>
    ) : (
      <Fragment key={index}>{block.node}</Fragment>
    ),
  );
};
