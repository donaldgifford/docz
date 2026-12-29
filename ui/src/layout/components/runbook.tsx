import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";
import {
  Alert,
  AlertTitle,
} from "@donaldgifford/design-system/components/alert";
import { Badge } from "@donaldgifford/design-system/components/badge";
import {
  Card,
  CardAction,
  CardContent,
  CardHeader,
  CardTitle,
} from "@donaldgifford/design-system/components/card";
import { Checkbox } from "@donaldgifford/design-system/components/checkbox";
import { Fragment, type ReactNode } from "react";

import {
  groupBy,
  headingId,
  headingIdIn,
  inAny,
  isHeading,
  isList,
  nodes,
  PartProse,
  Parts,
  runs,
  split,
  type SectionDrawer,
} from "@/layout/components/parts";

import type {
  LayoutProcedure,
  LayoutScenario,
  LayoutSection,
  LayoutStep,
} from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * A runbook's `procedures` and `scenarios` (DESIGN-0032 §4). A procedure
 * is a card: its steps as rows carrying the ids an operator quotes
 * ("2.4"), its verification as boxes to tick off by eye, and its
 * rollback set apart. A troubleshooting scenario is a disclosure, closed
 * until it is the one that is happening.
 *
 * `checklist` is its prerequisites, as the same boxes, and
 * `last-verified` the record of its last run, in a card.
 */

/** A step's anchor, as the exported page writes it: `step-2-4-1`. */
function stepAnchor(id: string): string {
  return `step-${id.toLowerCase().replaceAll(".", "-")}`;
}

function StepList({
  list,
  steps,
}: {
  list: RenderedBlock;
  steps: readonly LayoutStep[];
}) {
  return (
    <ol className="doc-part-list" data-line={list.line}>
      {list
        .children()
        .filter((item) => item.tag === "li")
        .map((item) => {
          const step = steps.find((s) => s.lines.start === item.line);
          return (
            <li
              key={item.line}
              id={step === undefined ? undefined : stepAnchor(step.id)}
              data-line={item.line}
              data-step={step?.id}
              className="grid scroll-mt-20 grid-cols-[3.5rem_1fr] items-start gap-3"
            >
              <span className="justify-self-start">
                {step !== undefined && (
                  <Badge variant="outline" className="font-mono">
                    {step.id}
                  </Badge>
                )}
              </span>
              <PartProse>{item.inner()}</PartProse>
            </li>
          );
        })}
    </ol>
  );
}

/**
 * A list as boxes nobody can tick: what to confirm, read off the page.
 * An item the document already ticked (`- [x]`) keeps its tick.
 */
export function CheckList({
  list,
  label,
}: {
  list: RenderedBlock;
  label: string;
}) {
  return (
    <ul className="doc-part-list" data-line={list.line}>
      {list
        .children()
        .filter((item) => item.tag === "li")
        .map((item) => (
          <li
            key={item.line}
            data-line={item.line}
            data-check=""
            className="grid grid-cols-[16px_1fr] items-start gap-3"
          >
            <Checkbox
              checked={item.checked === true}
              readOnly
              tabIndex={-1}
              aria-label={label}
              className="mt-0.5"
            />
            <PartProse>{item.inner()}</PartProse>
          </li>
        ))}
    </ul>
  );
}

/** A region's blocks with each list drawn by `draw` and the rest kept. */
function withLists(
  blocks: readonly RenderedBlock[],
  draw: (list: RenderedBlock) => ReactNode,
): ReactNode {
  return blocks.map((block, index) =>
    isList(block) ? (
      <Fragment key={index}>{draw(block)}</Fragment>
    ) : (
      <PartProse key={index}>{block.node}</PartProse>
    ),
  );
}

function ProcedureCard({
  section,
  procedure,
  blocks,
}: {
  section: LayoutSection;
  procedure: LayoutProcedure;
  blocks: readonly RenderedBlock[];
}) {
  const { head, rest } = split(blocks, procedure.line);
  const groups = groupBy(rest, (block) =>
    inAny(block.line, procedure.step_lists)
      ? "steps"
      : inAny(block.line, procedure.verification)
        ? "verification"
        : inAny(block.line, procedure.rollback_lists)
          ? "rollback"
          : "prose",
  );
  return (
    <Card className="gap-3 py-4" data-procedure={procedure.token}>
      <CardHeader className="flex items-baseline justify-between gap-3 px-5">
        {head === undefined ? (
          <CardTitle>{procedure.title}</CardTitle>
        ) : (
          head.node
        )}
        <CardAction className="shrink-0 font-mono text-xs text-muted-foreground">
          {procedure.steps.length}{" "}
          {procedure.steps.length === 1 ? "step" : "steps"}
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 px-5">
        {groups.map((group, index) => {
          if (group.key === "prose") {
            return <PartProse key={index}>{nodes(group.blocks)}</PartProse>;
          }
          if (group.key === "steps") {
            return (
              <Fragment key={index}>
                {withLists(group.blocks, (list) => (
                  <StepList list={list} steps={procedure.steps} />
                ))}
              </Fragment>
            );
          }
          if (group.key === "verification") {
            return (
              <Fragment key={index}>
                {withLists(group.blocks, (list) => (
                  <CheckList list={list} label="To verify" />
                ))}
              </Fragment>
            );
          }
          // The note stands in for the "Rollback" heading.
          return (
            <Alert
              key={index}
              role="note"
              variant="destructive"
              id={headingIdIn(section, procedure.rollback_lists)}
              data-rollback=""
              className="scroll-mt-20"
            >
              <AlertTitle>Rollback</AlertTitle>
              <div className="mt-2 flex flex-col gap-3">
                {withLists(
                  group.blocks.filter((block) => !isHeading(block)),
                  (list) => (
                    <StepList list={list} steps={procedure.rollback} />
                  ),
                )}
              </div>
            </Alert>
          );
        })}
      </CardContent>
    </Card>
  );
}

export const drawProcedures: SectionDrawer = ({ section, blocks }) => {
  const procedures = section.facts?.procedures?.procedures ?? [];
  // A procedure starts at its heading; the first one's lines open with
  // the section's own.
  const groups = runs(
    blocks,
    procedures.map((procedure) => ({
      ...procedure,
      lines: { start: procedure.line, end: procedure.lines.end },
    })),
  );
  if (!groups.some((group) => group.item !== undefined)) {
    return undefined;
  }
  return groups.map((group, index) =>
    group.item === undefined ? (
      <Fragment key={index}>
        {nodes(group.blocks.filter((block) => block.tag !== "hr"))}
      </Fragment>
    ) : (
      <Parts key={index}>
        <ProcedureCard
          section={section}
          procedure={group.item}
          blocks={group.blocks}
        />
      </Parts>
    ),
  );
};

function Scenario({
  section,
  scenario,
  blocks,
}: {
  section: LayoutSection;
  scenario: LayoutScenario;
  blocks: readonly RenderedBlock[];
}) {
  const { head, rest } = split(blocks, scenario.line);
  const count = scenario.steps.length;
  return (
    <div
      id={headingId(section, scenario.line)}
      data-scenario={scenario.index}
      className="scroll-mt-20"
    >
      <Disclosure
        label={
          // The trigger truncates its label; a symptom wraps.
          <span className="block whitespace-normal" data-line={scenario.line}>
            {head === undefined ? scenario.name : head.inner()}
          </span>
        }
        value={`${String(count)} ${count === 1 ? "step" : "steps"}`}
      >
        <div className="flex flex-col gap-3">
          {withLists(rest, (list) =>
            inAny(list.line, scenario.step_lists) ? (
              <StepList list={list} steps={scenario.steps} />
            ) : (
              <PartProse>{list.node}</PartProse>
            ),
          )}
        </div>
      </Disclosure>
    </div>
  );
}

export const drawScenarios: SectionDrawer = ({ section, blocks }) => {
  const scenarios = section.facts?.scenarios?.scenarios ?? [];
  const groups = runs(
    blocks,
    scenarios.map((scenario) => ({
      ...scenario,
      lines: { start: scenario.line, end: scenario.lines.end },
    })),
  );
  if (!groups.some((group) => group.item !== undefined)) {
    return undefined;
  }
  return groups.map((group, index) =>
    group.item === undefined ? (
      <Fragment key={index}>
        {nodes(group.blocks.filter((block) => block.tag !== "hr"))}
      </Fragment>
    ) : (
      <Parts key={index}>
        <Scenario
          section={section}
          scenario={group.item}
          blocks={group.blocks}
        />
      </Parts>
    ),
  );
};

export const drawChecklist: SectionDrawer = ({ section, blocks }) => {
  const items = section.facts?.checklist?.items ?? [];
  const lists = blocks.filter(
    (block) =>
      isList(block) &&
      block.children().some((item) => items.includes(item.line)),
  );
  if (lists.length === 0) {
    return undefined;
  }
  return blocks.map((block, index) =>
    lists.includes(block) ? (
      <Parts key={index}>
        <CheckList list={block} label="Prerequisite" />
      </Parts>
    ) : (
      <Fragment key={index}>{block.node}</Fragment>
    ),
  );
};

export const drawLastVerified: SectionDrawer = ({ section, blocks }) => {
  const line = section.facts?.last_verified?.line;
  // The section's heading stays its title; everything under it is the
  // record.
  const body = blocks.filter((block) => !isHeading(block));
  if (line === undefined || !body.some((block) => block.tag === "table")) {
    return undefined;
  }
  return (
    <>
      {nodes(blocks.filter((block) => isHeading(block)))}
      <Parts>
        <Card data-last-verified="" className="border-t-2 border-t-success">
          <CardContent>
            <PartProse>{nodes(body)}</PartProse>
          </CardContent>
        </Card>
      </Parts>
    </>
  );
};
