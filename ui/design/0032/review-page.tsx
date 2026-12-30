/*
 * docz-review's page, as DESIGN-0032 §7 has it: the outline on the left,
 * the reader's document in the middle, the review panel on the right.
 * The panel's parts are the review page's own.
 */
import { Alert, AlertDescription, AlertTitle } from "@donaldgifford/design-system/components/alert";
import { Tabs, TabsList, TabsTrigger } from "@donaldgifford/design-system/components/tabs";
import { ModeToggle } from "@donaldgifford/design-system/shell/mode-toggle";
import { TopBarLayout } from "@donaldgifford/design-system/shell/top-bar";
import { useState } from "react";

import { useGetDoc } from "@/api/__generated__/docz-api";
import { TocList } from "@/components/doc-rail";
import { DocSurface } from "@/components/doc-surface";
import { useAppearance } from "@/lib/appearance";
import { typeColor } from "@/lib/colors";
import { ReviewButton, StateBadge } from "@/review/controls";
import { QuestionCards } from "@/review/questions";
import { StatusSelect } from "@/review/status";

import { DocumentHeader, DocumentView, useLayout } from "./document-view";
import { SAMPLE } from "./export-page";

export function Component() {
  const query = useGetDoc(...SAMPLE);
  const doc = query.data?.status === 200 ? query.data.data : undefined;
  const view = useLayout(doc);
  const { mode, toggleMode } = useAppearance();
  const [answers, setAnswers] = useState({});
  const [status, setStatus] = useState("");
  if (doc === undefined || view === undefined) return null;

  const questions = (view.layout.sections.find((s) => s.component === "questions")?.questions ?? []).map((q) => ({
    number: q.number,
    title: q.title,
    line: 0,
    options: q.options.map((o) => ({ ...o, text: o.text.replaceAll("`", ""), line: 0 })),
    resolved: q.resolution === "" ? null : { date: "2026-07-10", choice: "a", note: "", line: 0 },
  }));

  return (
    <div className="min-h-screen bg-background text-foreground">
      <TopBarLayout
        start={
          <div className="flex h-full items-center gap-4">
            <span className="font-semibold">docz-review</span>
            <Tabs value="impl" className="h-full">
              <TabsList variant="line" className="h-full">
                <TabsTrigger value="design">DESIGN-0001</TabsTrigger>
                <TabsTrigger value="impl">IMPL-0001</TabsTrigger>
              </TabsList>
            </Tabs>
          </div>
        }
        end={
          <>
            <span className="mr-2 font-mono text-xs text-muted-foreground">round 2</span>
            <StateBadge state="pending" />
            <ModeToggle mode={mode} onToggle={toggleMode} />
          </>
        }
      />
      <div className="mx-auto grid w-full max-w-[1480px] grid-cols-[minmax(0,1fr)_340px] gap-x-10 px-5 py-7 min-[1400px]:grid-cols-[190px_minmax(0,1fr)_340px]">
        <aside className="hidden min-[1400px]:block">
          <div className="sticky top-[64px]">
            <TocList toc={view.toc} label="Outline" />
          </div>
        </aside>
        <main className="min-w-0">
          <DocumentHeader doc={doc} summary={view.layout.summary} status="In Progress" />
          <Alert className="mb-8">
            <AlertTitle>1 finding · impl.task.verify-no-command</AlertTitle>
            <AlertDescription>Phase 3, task 5 says “verify” and names no command.</AlertDescription>
          </Alert>
          <DocSurface accent={typeColor(doc.type)}>
            <DocumentView layout={view.layout} review />
          </DocSurface>
        </main>
        <aside aria-label="Review">
          <div className="sticky top-[64px] flex max-h-[calc(100vh-88px)] flex-col gap-4 overflow-y-auto pr-1">
            <QuestionCards questions={questions} answers={answers} onChange={setAnswers} />
            <p className="text-xs text-muted-foreground">Select text in the document to annotate it.</p>
            <StatusSelect statuses={["Draft", "In Progress", "Completed"]} current="In Progress" value={status} onChange={setStatus} />
            <div className="flex flex-wrap gap-2">
              <ReviewButton variant="primary">Submit</ReviewButton>
              <ReviewButton>Approve</ReviewButton>
              <ReviewButton>Dismiss</ReviewButton>
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}
