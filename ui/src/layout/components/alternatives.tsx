import { Badge } from "@donaldgifford/design-system/components/badge";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@donaldgifford/design-system/components/card";
import { cn } from "@donaldgifford/design-system/lib/utils";
import { Fragment, type ReactNode } from "react";

import {
  headingId,
  isList,
  nodes,
  PartProse,
  Parts,
  runs,
  split,
  type SectionDrawer,
} from "@/layout/components/parts";

import type { LayoutAlternative } from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * `alternatives`: the options a document weighed, one card each, the
 * chosen one marked. A document writes them as a list of bold-led items
 * or as a level-3 section apiece, and the model says which.
 */

function AlternativeCard({
  alternative,
  line,
  id,
  title,
  children,
}: {
  alternative: LayoutAlternative | undefined;
  line: number;
  id?: string | undefined;
  title?: ReactNode;
  children: ReactNode;
}) {
  const chosen = alternative?.chosen === true;
  return (
    <Card
      id={id}
      data-line={line}
      data-alternative={alternative === undefined ? undefined : ""}
      data-chosen={chosen ? "" : undefined}
      className={cn("scroll-mt-20", chosen && "border-primary")}
    >
      {(title !== undefined || chosen) && (
        <CardHeader className="flex items-start justify-between gap-2">
          <CardTitle className="text-sm">{title}</CardTitle>
          {chosen && <Badge variant="success">chosen</Badge>}
        </CardHeader>
      )}
      <CardContent>
        <PartProse>{children}</PartProse>
      </CardContent>
    </Card>
  );
}

function ItemCards({
  list,
  alternatives,
}: {
  list: RenderedBlock;
  alternatives: readonly LayoutAlternative[];
}) {
  return (
    <Parts className="grid gap-3 sm:grid-cols-2">
      {list
        .children()
        .filter((item) => item.tag === "li")
        .map((item) => (
          <AlternativeCard
            key={item.line}
            line={item.line}
            alternative={alternatives.find((a) => a.line === item.line)}
          >
            {item.inner()}
          </AlternativeCard>
        ))}
    </Parts>
  );
}

export const drawAlternatives: SectionDrawer = ({ section, blocks }) => {
  const facts = section.facts?.alternatives;
  const alternatives = facts?.alternatives ?? [];
  if (facts === undefined || alternatives.length === 0) {
    return undefined;
  }
  if (facts.form === "items") {
    const lists = blocks.filter(
      (block) =>
        isList(block) &&
        block
          .children()
          .some((item) => alternatives.some((a) => a.line === item.line)),
    );
    if (lists.length === 0) {
      return undefined;
    }
    return blocks.map((block, index) =>
      lists.includes(block) ? (
        <ItemCards key={index} list={block} alternatives={alternatives} />
      ) : (
        <Fragment key={index}>{block.node}</Fragment>
      ),
    );
  }
  const groups = runs(blocks, alternatives);
  if (!groups.some((group) => group.item !== undefined)) {
    return undefined;
  }
  // Sections with nothing between them share a grid.
  const rows: ReactNode[] = [];
  let grid: ReactNode[] = [];
  const flush = () => {
    if (grid.length > 0) {
      rows.push(
        <Parts key={rows.length} className="grid gap-3 sm:grid-cols-2">
          {grid}
        </Parts>,
      );
      grid = [];
    }
  };
  for (const group of groups) {
    const { item } = group;
    if (item === undefined) {
      flush();
      rows.push(<Fragment key={rows.length}>{nodes(group.blocks)}</Fragment>);
      continue;
    }
    const { head, rest } = split(group.blocks, item.line);
    grid.push(
      <AlternativeCard
        key={item.line}
        line={item.line}
        alternative={item}
        id={head === undefined ? undefined : headingId(section, item.line)}
        title={head?.inner()}
      >
        {nodes(rest)}
      </AlternativeCard>,
    );
  }
  flush();
  return rows;
};
