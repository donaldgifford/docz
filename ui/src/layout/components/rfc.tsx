import { Badge } from "@donaldgifford/design-system/components/badge";
import { IconTarget } from "@tabler/icons-react";
import { Fragment } from "react";

import {
  isList,
  PartProse,
  Parts,
  type SectionDrawer,
} from "@/layout/components/parts";

import type { LayoutCriterion } from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * An RFC's `risks` and `criteria`. A risks table stays the table the
 * document wrote, under a count of its rows. Each success criterion is
 * a row of its own, marked when it names a command that checks it.
 */

export const drawRisks: SectionDrawer = ({ section, blocks }) => {
  const tables = section.facts?.risks?.tables ?? [];
  const counted = blocks.filter(
    (block) =>
      block.tag === "table" &&
      tables.some((table) => table.line === block.line),
  );
  if (counted.length === 0) {
    return undefined;
  }
  return blocks.map((block, index) => {
    const table = counted.includes(block)
      ? tables.find((candidate) => candidate.line === block.line)
      : undefined;
    return (
      <Fragment key={index}>
        {table !== undefined && (
          <Parts className="font-mono text-xs text-muted-foreground">
            <span data-risks={table.rows}>
              {table.rows} {table.rows === 1 ? "risk" : "risks"}
            </span>
          </Parts>
        )}
        {block.node}
      </Fragment>
    );
  });
};

function Criteria({
  list,
  criteria,
}: {
  list: RenderedBlock;
  criteria: readonly LayoutCriterion[];
}) {
  return (
    <Parts>
      <ul className="doc-part-list" data-line={list.line}>
        {list
          .children()
          .filter((item) => item.tag === "li")
          .map((item) => {
            const criterion = criteria.find((c) => c.line === item.line);
            return (
              <li
                key={item.line}
                data-line={item.line}
                data-criterion={criterion === undefined ? undefined : ""}
                data-executable={
                  criterion?.executable === true ? "" : undefined
                }
                className="grid grid-cols-[16px_1fr_auto] items-start gap-3 rounded-lg border bg-card px-3 py-2"
              >
                <IconTarget
                  aria-hidden="true"
                  className="mt-0.5 size-4 text-success"
                />
                <PartProse>{item.inner()}</PartProse>
                {criterion?.executable === true && (
                  <Badge variant="outline">has a command</Badge>
                )}
              </li>
            );
          })}
      </ul>
    </Parts>
  );
}

export const drawCriteria: SectionDrawer = ({ section, blocks }) => {
  const criteria = section.facts?.criteria?.criteria ?? [];
  const lists = blocks.filter(
    (block) =>
      isList(block) &&
      block
        .children()
        .some((item) => criteria.some((c) => c.line === item.line)),
  );
  if (lists.length === 0) {
    return undefined;
  }
  return blocks.map((block, index) =>
    lists.includes(block) ? (
      <Criteria key={index} list={block} criteria={criteria} />
    ) : (
      <Fragment key={index}>{block.node}</Fragment>
    ),
  );
};
