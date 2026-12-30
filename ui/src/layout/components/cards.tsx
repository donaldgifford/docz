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
  nodes,
  PartProse,
  Parts,
  runs,
  split,
  type Run,
  type SectionDrawer,
} from "@/layout/components/parts";

import type {
  LayoutCard,
  LayoutCardsFacts,
  LayoutCardVariant,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";

/*
 * `scope`, `cards`, and `consequences`: a section whose parts are read
 * side by side (in and out of scope, goals and non-goals, a decision's
 * positive, negative, and neutral consequences). Each part is a card
 * labelled by its own heading, with a rule in its variant's colour.
 */

const RULE: Record<LayoutCardVariant, string> = {
  ok: "border-t-success",
  bad: "border-t-destructive",
  neutral: "border-t-border-strong",
};

/** Class names are written out whole so Tailwind sees them. */
const COLUMNS: Record<number, string> = {
  1: "",
  2: "sm:grid-cols-2",
  3: "sm:grid-cols-2 lg:grid-cols-3",
};

function CardOf({
  section,
  run,
}: {
  section: LayoutSection;
  run: Run<LayoutCard> & { item: LayoutCard };
}) {
  const card = run.item;
  const { head, rest } = split(run.blocks, card.heading);
  return (
    <Card
      id={head === undefined ? undefined : headingId(section, card.heading)}
      data-card={card.kind}
      data-variant={card.variant}
      className={cn("scroll-mt-20 border-t-2", RULE[card.variant])}
    >
      <CardHeader className="block">
        <CardTitle
          className="text-label font-medium tracking-label text-muted-foreground uppercase"
          data-line={head?.line}
        >
          {head === undefined ? card.label : head.inner()}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <PartProse>{nodes(rest)}</PartProse>
      </CardContent>
    </Card>
  );
}

function drawCards(
  section: LayoutSection,
  groups: readonly Run<LayoutCard>[],
): ReactNode {
  // Cards with nothing between them share a grid.
  const rows: (Run<LayoutCard> | (Run<LayoutCard> & { item: LayoutCard })[])[] =
    [];
  for (const group of groups) {
    const { item } = group;
    if (item === undefined) {
      rows.push(group);
      continue;
    }
    const last = rows.at(-1);
    if (Array.isArray(last)) {
      last.push({ ...group, item });
    } else {
      rows.push([{ ...group, item }]);
    }
  }
  return rows.map((row, index) =>
    Array.isArray(row) ? (
      <Parts
        key={index}
        className={cn("grid gap-3", COLUMNS[Math.min(row.length, 3)])}
      >
        {row.map((run) => (
          <CardOf key={run.item.kind} section={section} run={run} />
        ))}
      </Parts>
    ) : (
      <Fragment key={index}>{nodes(row.blocks)}</Fragment>
    ),
  );
}

function drawer(
  factsOf: (section: LayoutSection) => LayoutCardsFacts | undefined,
): SectionDrawer {
  return ({ section, blocks }) => {
    const groups = runs(blocks, factsOf(section)?.cards ?? []);
    if (!groups.some((group) => group.item !== undefined)) {
      return undefined;
    }
    return drawCards(section, groups);
  };
}

export const drawScope = drawer((section) => section.facts?.scope);
export const drawGoals = drawer((section) => section.facts?.cards);
export const drawConsequences = drawer(
  (section) => section.facts?.consequences,
);
