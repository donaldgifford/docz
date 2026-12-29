import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";
import { Alert } from "@donaldgifford/design-system/components/alert";
import { Badge } from "@donaldgifford/design-system/components/badge";
import { cn } from "@donaldgifford/design-system/lib/utils";
import { Fragment } from "react";

import {
  headingId,
  inAny,
  isList,
  nodes,
  PartProse,
  Parts,
  runs,
  split,
  type SectionDrawer,
} from "@/layout/components/parts";

import type {
  LayoutQuestion,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

/*
 * `questions`: a document's open questions, one disclosure each
 * (DESIGN-0032 §4). An open question is open on the page and a resolved
 * one is closed with its choice beside its title. Inside are the
 * question's own nodes: its options as rows, the recommended one marked,
 * and each resolution as a note.
 */

function Options({
  list,
  question,
}: {
  list: RenderedBlock;
  question: LayoutQuestion;
}) {
  return (
    <ul className="doc-part-list" data-line={list.line}>
      {list
        .children()
        .filter((item) => item.tag === "li")
        .map((item) => {
          const option = question.options.find((o) => o.line === item.line);
          const chosen =
            option !== undefined && question.resolved?.choice === option.letter;
          return (
            <li
              key={item.line}
              data-line={item.line}
              data-option={option?.letter}
              data-recommended={option?.recommended === true ? "" : undefined}
              data-chosen={chosen ? "" : undefined}
              className={cn(
                "grid grid-cols-[1fr_auto] items-start gap-2 rounded-md px-2 py-1.5",
                option?.recommended === true && "bg-primary/10",
              )}
            >
              <PartProse>{item.inner()}</PartProse>
              <span className="flex gap-1">
                {option?.recommended === true && (
                  <Badge variant="info">recommended</Badge>
                )}
                {chosen && <Badge variant="success">chosen</Badge>}
              </span>
            </li>
          );
        })}
    </ul>
  );
}

function Question({
  section,
  question,
  blocks,
}: {
  section: LayoutSection;
  question: LayoutQuestion;
  blocks: readonly RenderedBlock[];
}) {
  const { head, rest } = split(blocks, question.line);
  const resolved = question.resolved;
  return (
    <div
      id={headingId(section, question.line)}
      data-question={question.number}
      data-resolved={resolved === undefined ? undefined : resolved.choice}
      className="scroll-mt-20"
    >
      <Disclosure
        defaultOpen={resolved === undefined}
        label={
          // The trigger truncates its label; a question's title wraps.
          <span className="block whitespace-normal" data-line={question.line}>
            {head === undefined ? question.title : head.inner()}
          </span>
        }
        value={
          resolved === undefined
            ? "open"
            : resolved.choice === ""
              ? "resolved"
              : `resolved · ${resolved.choice}`
        }
      >
        <div className="flex flex-col gap-3">
          {rest.map((block, index) => {
            if (
              isList(block) &&
              block
                .children()
                .some((item) =>
                  question.options.some((o) => o.line === item.line),
                )
            ) {
              return <Options key={index} list={block} question={question} />;
            }
            if (
              block.tag === "blockquote" &&
              inAny(block.line, question.resolutions)
            ) {
              return (
                <Alert
                  key={index}
                  role="note"
                  variant="success"
                  data-resolution=""
                  data-line={block.line}
                >
                  <PartProse>{block.inner()}</PartProse>
                </Alert>
              );
            }
            return <PartProse key={index}>{block.node}</PartProse>;
          })}
        </div>
      </Disclosure>
    </div>
  );
}

export const drawQuestions: SectionDrawer = ({ section, blocks }) => {
  const questions = section.facts?.questions?.questions ?? [];
  // A question starts at its heading: what a region holds above its
  // first one is the section's intro.
  const groups = runs(
    blocks,
    questions.map((question) => ({
      ...question,
      lines: { start: question.line, end: question.lines.end },
    })),
  );
  const first = groups.findIndex((group) => group.item !== undefined);
  if (first < 0) {
    return undefined;
  }
  const open = questions.filter((q) => q.resolved === undefined).length;
  return groups.map((group, index) => {
    if (group.item === undefined) {
      return <Fragment key={index}>{nodes(group.blocks)}</Fragment>;
    }
    return (
      <Fragment key={index}>
        {index === first && (
          <Parts className="flex items-center gap-2 font-mono text-xs text-muted-foreground">
            <span data-testid="questions-count" className="contents">
              <Badge variant={open > 0 ? "warning" : "success"}>
                {open} open
              </Badge>
              {questions.length - open} resolved
            </span>
          </Parts>
        )}
        <Parts>
          <Question
            section={section}
            question={group.item}
            blocks={group.blocks}
          />
        </Parts>
      </Fragment>
    );
  });
};
