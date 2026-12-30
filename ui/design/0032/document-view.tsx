/*
 * The prototype of DESIGN-0032's DocumentView: one scrolling page, a
 * section per region, a component per kind. Prose goes through the
 * site's own markdown pipeline; every component is the design system's.
 */
import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";
import { ProgressBar } from "@donaldgifford/design-system/blocks/progress-bar";
import { SegmentedControl } from "@donaldgifford/design-system/blocks/segmented-control";
import { Alert, AlertDescription, AlertTitle } from "@donaldgifford/design-system/components/alert";
import { Badge } from "@donaldgifford/design-system/components/badge";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@donaldgifford/design-system/components/card";
import { Checkbox } from "@donaldgifford/design-system/components/checkbox";
import { useEffect, useMemo, useState, type ReactNode } from "react";

import { StatusPill } from "@/components/badges";
import { renderMarkdown, type TocEntry } from "@/markdown/processor";

import type { Document } from "@/api/__generated__/docz-api.schemas";
import { buildLayout, type Layout, type Phase, type QuestionFact, type Section } from "./model";

const cache = new Map<string, Promise<ReactNode>>();

/** Markdown through the site's pipeline; the nodes come back unwrapped. */
export function Md({ source }: { source: string }) {
  const [content, setContent] = useState<ReactNode>(null);
  useEffect(() => {
    let live = true;
    let pending = cache.get(source);
    if (pending === undefined) {
      pending = renderMarkdown(source).then((r) => r.content);
      cache.set(source, pending);
    }
    void pending.then((c) => {
      if (live) setContent(c);
    });
    return () => {
      live = false;
    };
  }, [source]);
  return <>{content}</>;
}

/** A component's box: out of the prose face and measure, into the chrome's. */
function Parts({ children, className = "" }: { children: ReactNode; className?: string }) {
  return (
    <div className={`doc-parts font-sans text-sm leading-normal text-foreground ${className}`}>
      {children}
    </div>
  );
}

type Filter = "all" | "open" | "done";
const FILTERS = [
  { value: "all", label: "All" },
  { value: "open", label: "Open" },
  { value: "done", label: "Done" },
] as const;

function PhaseCard({ phase, filter }: { phase: Phase; filter: Filter }) {
  const shown = phase.tasks.filter(
    (t) => filter === "all" || (filter === "done" ? t.state === "done" : t.state !== "done"),
  );
  const pct = phase.total === 0 ? 0 : (phase.done / phase.total) * 100;
  return (
    <Card className="gap-3 py-4">
      <CardHeader className="grid-rows-1 px-5">
        <CardTitle render={<h3 id={phase.id} />} className="scroll-mt-20 text-base font-semibold">
          {phase.title}
        </CardTitle>
        <CardAction className="font-mono text-xs text-muted-foreground">
          {phase.done} / {phase.total}
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 px-5">
        <ProgressBar value={pct} label={`${phase.title} progress`} />
        {phase.intro !== "" && (
          <div className="phase-md text-muted-foreground">
            <Md source={phase.intro} />
          </div>
        )}
        <ul className="flex flex-col gap-2">
          {shown.map((task, i) => (
            <li key={i} className="grid grid-cols-[16px_1fr] items-start gap-3">
              <Checkbox
                checked={task.state === "done"}
                readOnly
                aria-label={task.state}
                className="mt-0.5"
              />
              <div className={`phase-md ${task.state === "done" ? "text-muted-foreground" : ""}`}>
                <Md source={task.text} />
                {task.state === "deferred" && (
                  <span className="mt-1 flex items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant="warning">deferred</Badge>
                    {task.note}
                  </span>
                )}
              </div>
            </li>
          ))}
          {shown.length === 0 && (
            <li className="text-xs text-muted-foreground">No {filter} tasks in this phase.</li>
          )}
        </ul>
        {phase.criteria !== "" && filter === "all" && (
          <Alert>
            <AlertTitle>Success criteria</AlertTitle>
            <AlertDescription className="phase-md">
              <Md source={phase.criteria} />
            </AlertDescription>
          </Alert>
        )}
      </CardContent>
    </Card>
  );
}

function Phases({ section }: { section: Section }) {
  const [filter, setFilter] = useState<Filter>("all");
  const phases = section.phases ?? [];
  const done = phases.filter((p) => p.total > 0 && p.done === p.total).length;
  return (
    <>
      <Md source={section.intro ?? ""} />
      <Parts className="flex flex-col gap-3">
        <div className="flex items-center justify-between gap-3">
          <span className="font-mono text-xs text-muted-foreground">
            {done} of {phases.length} phases complete
          </span>
          <SegmentedControl label="Tasks shown" options={FILTERS} value={filter} onValueChange={setFilter} />
        </div>
        {phases.map((phase) => (
          <PhaseCard key={phase.id} phase={phase} filter={filter} />
        ))}
      </Parts>
    </>
  );
}

function Scope({ section }: { section: Section }) {
  return (
    <Parts className="grid gap-3 sm:grid-cols-2">
      <Card className="border-t-2 border-t-success">
        <CardHeader>
          <CardTitle className="text-label font-medium tracking-label text-muted-foreground uppercase">
            In scope
          </CardTitle>
        </CardHeader>
        <CardContent className="phase-md">
          <Md source={section.scope?.inScope ?? ""} />
        </CardContent>
      </Card>
      <Card className="border-t-2 border-t-border-strong">
        <CardHeader>
          <CardTitle className="text-label font-medium tracking-label text-muted-foreground uppercase">
            Out of scope
          </CardTitle>
        </CardHeader>
        <CardContent className="phase-md">
          <Md source={section.scope?.outOfScope ?? ""} />
        </CardContent>
      </Card>
    </Parts>
  );
}

function QuestionRow({ question }: { question: QuestionFact }) {
  const open = question.resolution === "";
  return (
    <Disclosure
      defaultOpen={open}
      label={
        <span className="flex items-center gap-2">
          <span className="font-mono text-muted-foreground">{question.number}</span>
          {question.title}
        </span>
      }
      value={open ? "open" : "resolved"}
    >
      <ul className="flex flex-col gap-1">
        {question.options.map((option) => (
          <li
            key={option.letter}
            className={`grid grid-cols-[20px_1fr_auto] items-start gap-2 rounded-md px-2 py-1.5 ${option.recommended ? "bg-primary/10" : ""}`}
          >
            <span className={`font-mono ${option.recommended ? "text-primary" : "text-muted-foreground"}`}>
              {option.letter}.
            </span>
            <span className="phase-md">
              <Md source={option.text} />
            </span>
            {option.recommended && <Badge variant="info">recommended</Badge>}
          </li>
        ))}
      </ul>
      {!open && <p className="mt-3 text-muted-foreground">{question.resolution}</p>}
    </Disclosure>
  );
}

function Questions({ section, review }: { section: Section; review: boolean }) {
  const questions = section.questions ?? [];
  const open = questions.filter((q) => q.resolution === "").length;
  return (
    <Parts className="flex flex-col gap-2">
      <div className="flex items-center gap-2 font-mono text-xs text-muted-foreground">
        <Badge variant={open > 0 ? "warning" : "success"}>{open} open</Badge>
        {questions.length - open} resolved
        {review && <span className="ml-auto">answer them in the panel →</span>}
      </div>
      {questions.map((q) => (
        <QuestionRow key={q.number} question={q} />
      ))}
    </Parts>
  );
}

function SectionView({ section, review }: { section: Section; review: boolean }) {
  if (section.component === "text") {
    return <Md source={`## ${section.title}\n\n${section.body}`} />;
  }
  return (
    <>
      <Md source={`## ${section.title}`} />
      {section.component === "phases" && <Phases section={section} />}
      {section.component === "scope" && <Scope section={section} />}
      {section.component === "questions" && <Questions section={section} review={review} />}
    </>
  );
}

/** The model and the rail's entries for one document. */
export function useLayout(doc: Document | undefined): { layout: Layout; toc: TocEntry[] } | undefined {
  return useMemo(() => {
    if (doc?.raw_md === undefined) return undefined;
    const layout = buildLayout(doc.raw_md);
    const first = layout.sections[0];
    if (first !== undefined && first.component === "text") {
      // The header lifts the lead paragraph, so the section does not repeat it.
      first.body = first.body.trim().split(/\n\s*\n/).slice(1).join("\n\n");
    }
    const toc: TocEntry[] = [];
    for (const section of layout.sections) {
      toc.push({ depth: 2, text: section.title, id: section.id });
      for (const phase of section.phases ?? []) {
        toc.push({ depth: 3, text: phase.title, id: phase.id });
      }
    }
    return { layout, toc };
  }, [doc]);
}

function idParts(docId: string): string {
  const at = docId.lastIndexOf("-");
  return at <= 0 ? docId : `${docId.slice(0, at).toUpperCase()} / ${docId.slice(at + 1)}`;
}

/** One header: the site's own, with the summary the model lifted. */
export function DocumentHeader({ doc, summary, status }: { doc: Document; summary: string; status?: string }) {
  return (
    <header className="mb-6">
      <div className="mb-4 flex items-center gap-3 font-mono text-[14px] tracking-[0.04em] text-primary after:h-px after:flex-1 after:bg-gradient-to-r after:from-primary/40 after:to-transparent after:content-['']">
        <span>{idParts(doc.doc_id)}</span>
      </div>
      <h1 className="font-serif text-[clamp(1.9rem,4.5vw,2.6rem)] leading-[1.14] font-bold text-foreground">
        {doc.title}
      </h1>
      {summary !== "" && (
        <p className="mt-4 max-w-[66ch] font-serif text-[19px] leading-[1.6] text-muted-foreground">{summary}</p>
      )}
      <div className="mt-4 flex flex-wrap items-center gap-[14px] font-mono text-[13px] text-muted-foreground">
        <StatusPill status={status ?? doc.status} />
        <span>·</span>
        <span>{doc.author === "" ? "unassigned" : doc.author}</span>
        <span>·</span>
        <span>created {doc.created}</span>
      </div>
    </header>
  );
}

export function DocumentView({ layout, review = false }: { layout: Layout; review?: boolean }) {
  return (
    <article className="doc-prose">
      {layout.sections.map((section) => (
        <SectionView key={section.id} section={section} review={review} />
      ))}
    </article>
  );
}
