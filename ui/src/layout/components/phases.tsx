import { ProgressBar } from "@donaldgifford/design-system/blocks/progress-bar";
import { SegmentedControl } from "@donaldgifford/design-system/blocks/segmented-control";
import {
  Alert,
  AlertDescription,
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
import { Fragment, useState, type ReactNode } from "react";

import {
  groupBy,
  headingIdIn,
  inAny,
  isHeading,
  isList,
  nodes,
  PartProse,
  Parts,
  runs,
  split,
  type Run,
  type SectionDrawer,
} from "@/layout/components/parts";

import type {
  LayoutPhase,
  LayoutSection,
  LayoutTask,
} from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * `phases`: an IMPL's phases, one card each (DESIGN-0032 §4). The card
 * holds the phase's own heading, its count and bar, its prose, its tasks
 * as read-only boxes, and its success criteria. One filter above the
 * first card shows every task, the open ones, or the done ones.
 */

type Filter = "all" | "open" | "done";

const FILTERS = [
  { value: "all", label: "All" },
  { value: "open", label: "Open" },
  { value: "done", label: "Done" },
] as const;

function shown(task: LayoutTask, filter: Filter): boolean {
  if (filter === "all") {
    return true;
  }
  return filter === "done" ? task.state === "done" : task.state !== "done";
}

function TaskList({
  list,
  phase,
  filter,
  id,
}: {
  list: RenderedBlock;
  phase: LayoutPhase;
  filter: Filter;
  id: string | undefined;
}) {
  const items = list.children().filter((item) => item.tag === "li");
  const rows = items.flatMap((item): ReactNode[] => {
    const task = phase.tasks.find((t) => t.lines.start === item.line);
    if (task === undefined) {
      // An item that is no task: a note among them, kept where it is.
      return filter === "all"
        ? [
            <li key={item.line} data-line={item.line} className="pl-7">
              <PartProse>{item.inner()}</PartProse>
            </li>,
          ]
        : [];
    }
    if (!shown(task, filter)) {
      return [];
    }
    const done = task.state === "done";
    return [
      <li
        key={item.line}
        data-line={item.line}
        data-task={task.id}
        data-state={task.state}
        className="grid grid-cols-[16px_1fr] items-start gap-3"
      >
        <Checkbox
          checked={done}
          readOnly
          tabIndex={-1}
          aria-label={`Task ${task.id}, ${task.state}`}
          className="mt-0.5"
        />
        <PartProse className={done ? "text-muted-foreground" : undefined}>
          {item.inner()}
          {(task.state === "skipped" || task.state === "deferred") && (
            <>
              {" "}
              <Badge variant="warning">{task.state}</Badge>
            </>
          )}
        </PartProse>
      </li>,
    ];
  });
  return (
    <ul id={id} data-line={list.line} className="doc-part-list">
      {rows}
      {rows.length === 0 && (
        <li className="text-xs text-muted-foreground">
          No {filter} tasks in this phase.
        </li>
      )}
    </ul>
  );
}

function PhaseCard({
  section,
  phase,
  blocks,
  filter,
}: {
  section: LayoutSection;
  phase: LayoutPhase;
  blocks: readonly RenderedBlock[];
  filter: Filter;
}) {
  const { head, rest } = split(blocks, phase.line);
  const groups = groupBy(rest, (block) =>
    inAny(block.line, phase.task_lists)
      ? "tasks"
      : inAny(block.line, phase.criteria)
        ? "criteria"
        : "prose",
  );
  // The first list of the phase's tasks, and its criteria, stand in for
  // their headings, so each takes that heading's anchor.
  const tasksId = headingIdIn(section, phase.task_lists);
  const firstList = rest.find(
    (block) => isList(block) && inAny(block.line, phase.task_lists),
  );
  const criteriaId = headingIdIn(section, phase.criteria);
  const percent = phase.total === 0 ? 0 : (phase.done / phase.total) * 100;
  return (
    <Card className="gap-3 py-4" data-phase={phase.token}>
      <CardHeader className="flex items-baseline justify-between gap-3 px-5">
        {head === undefined ? <CardTitle>{phase.title}</CardTitle> : head.node}
        <CardAction
          className="shrink-0 font-mono text-xs text-muted-foreground"
          data-count={`${String(phase.done)}/${String(phase.total)}`}
        >
          {phase.done} / {phase.total}
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 px-5">
        <ProgressBar value={percent} label={`${phase.title} progress`} />
        {groups.map((group, index) => {
          if (group.key === "prose") {
            return (
              <PartProse key={index} className="text-muted-foreground">
                {nodes(group.blocks)}
              </PartProse>
            );
          }
          const body = group.blocks.filter((block) => !isHeading(block));
          if (group.key === "criteria") {
            return filter === "all" ? (
              <Alert key={index} role="note" id={criteriaId}>
                <AlertTitle>Success criteria</AlertTitle>
                <AlertDescription>
                  <PartProse>{nodes(body)}</PartProse>
                </AlertDescription>
              </Alert>
            ) : null;
          }
          return (
            <Fragment key={index}>
              {body.map((block, at) => {
                if (!isList(block)) {
                  return <PartProse key={at}>{block.node}</PartProse>;
                }
                return (
                  <TaskList
                    key={at}
                    list={block}
                    phase={phase}
                    filter={filter}
                    id={block === firstList ? tasksId : undefined}
                  />
                );
              })}
            </Fragment>
          );
        })}
      </CardContent>
    </Card>
  );
}

function Phases({
  section,
  groups,
}: {
  section: LayoutSection;
  groups: readonly Run<LayoutPhase>[];
}) {
  const [filter, setFilter] = useState<Filter>("all");
  const phases = groups.flatMap((group) =>
    group.item === undefined ? [] : [group.item],
  );
  const complete = phases.filter(
    (phase) => phase.total > 0 && phase.done === phase.total,
  ).length;
  const first = groups.findIndex((group) => group.item !== undefined);
  return groups.map((group, index) => {
    if (group.item === undefined) {
      // A rule beside a card divides what already stands apart.
      return (
        <Fragment key={index}>
          {nodes(group.blocks.filter((block) => block.tag !== "hr"))}
        </Fragment>
      );
    }
    return (
      <Fragment key={index}>
        {index === first && (
          <Parts className="flex flex-wrap items-center justify-between gap-3">
            <span
              className="font-mono text-xs text-muted-foreground"
              data-testid="phases-count"
            >
              {complete} of {phases.length} phases complete
              {section.count !== undefined &&
                ` · ${String(section.count.done)} of ${String(section.count.total)} tasks`}
            </span>
            <SegmentedControl
              label="Tasks shown"
              options={FILTERS}
              value={filter}
              onValueChange={setFilter}
            />
          </Parts>
        )}
        <Parts>
          <PhaseCard
            section={section}
            phase={group.item}
            blocks={group.blocks}
            filter={filter}
          />
        </Parts>
      </Fragment>
    );
  });
}

export const drawPhases: SectionDrawer = ({ section, blocks }) => {
  const phases = section.facts?.phases?.phases ?? [];
  // The first phase's lines open with the section's own heading and
  // intro, which stay text above the cards: a card starts at its heading.
  const groups = runs(
    blocks,
    phases.map((phase) => ({
      ...phase,
      lines: { start: phase.line, end: phase.lines.end },
    })),
  );
  if (!groups.some((group) => group.item !== undefined)) {
    return undefined;
  }
  return <Phases section={section} groups={groups} />;
};
