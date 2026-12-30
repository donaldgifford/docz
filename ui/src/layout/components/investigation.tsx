import { Alert } from "@donaldgifford/design-system/components/alert";
import { Badge } from "@donaldgifford/design-system/components/badge";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@donaldgifford/design-system/components/card";
import { Fragment } from "react";

import {
  isHeading,
  nodes,
  PartProse,
  Parts,
  runs,
  split,
  type SectionDrawer,
} from "@/layout/components/parts";

import type { LayoutFactsVerdictVerdict } from "@/api/__generated__/docz-api.schemas";

/*
 * An investigation's `findings` and `verdict`. Each finding is a card
 * under its own heading. The conclusion's answer is set apart in a note
 * coloured by what it answers: yes, no, or not settled.
 */

export const drawFindings: SectionDrawer = ({ section, blocks }) => {
  const findings = section.facts?.findings?.findings ?? [];
  const groups = runs(
    blocks,
    findings.map((finding) => ({
      ...finding,
      lines: { start: finding.line, end: finding.lines.end },
    })),
  );
  if (!groups.some((group) => group.item !== undefined)) {
    return undefined;
  }
  return groups.map((group, index) => {
    const { item } = group;
    if (item === undefined) {
      return <Fragment key={index}>{nodes(group.blocks)}</Fragment>;
    }
    const { head, rest } = split(group.blocks, item.line);
    return (
      <Parts key={index}>
        <Card data-finding={item.line} className="gap-3 py-4">
          <CardHeader className="block px-5">
            {head === undefined ? (
              <CardTitle>{item.title}</CardTitle>
            ) : (
              head.node
            )}
          </CardHeader>
          {rest.length > 0 && (
            <CardContent className="px-5">
              <PartProse>{nodes(rest)}</PartProse>
            </CardContent>
          )}
        </Card>
      </Parts>
    );
  });
};

const VERDICTS: Record<
  LayoutFactsVerdictVerdict,
  { variant: "success" | "destructive" | "warning" | "default"; label: string }
> = {
  yes: { variant: "success", label: "yes" },
  no: { variant: "destructive", label: "no" },
  inconclusive: { variant: "warning", label: "inconclusive" },
  unknown: { variant: "default", label: "" },
};

export const drawVerdict: SectionDrawer = ({ section, blocks }) => {
  const facts = section.facts?.verdict;
  if (facts === undefined) {
    return undefined;
  }
  // The answer's line can be inside the block that holds it.
  const answer = blocks
    .filter((block) => block.line <= facts.line && !isHeading(block))
    .at(-1);
  if (answer === undefined) {
    return undefined;
  }
  const { variant, label } = VERDICTS[facts.verdict];
  return blocks.map((block, index) =>
    block === answer ? (
      <Parts key={index}>
        <Alert role="note" variant={variant} data-verdict={facts.verdict}>
          {label !== "" && (
            <div>
              <Badge variant={variant === "default" ? "outline" : variant}>
                {label}
              </Badge>
            </div>
          )}
          <PartProse>{block.node}</PartProse>
        </Alert>
      </Parts>
    ) : (
      <Fragment key={index}>{block.node}</Fragment>
    ),
  );
};
