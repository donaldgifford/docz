import { useQuery } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";

import { ConfirmDialog } from "@/components/confirm-dialog";
import { StatusPill } from "@/components/badges";
import { DocSurface } from "@/components/doc-surface";
import { renderMarkdown } from "@/markdown/processor";
import { resolveAnchor } from "@/review/anchor";
import {
  AnnotationList,
  DocumentComment,
  SelectionPopover,
  type PendingSelection,
  useAnnotationPaint,
  useSelectionAnchor,
} from "@/review/annotations";
import { ReviewButton, StateBadge } from "@/review/controls";
import { compareRounds, markChangedRegions, RoundDiff } from "@/review/diff";
import {
  canApprove,
  hasActionable,
  isEmptyDraft,
  toRecordParts,
  type Draft,
} from "@/review/draft";
import { Findings } from "@/review/findings";
import { QuestionCards } from "@/review/questions";
import { StatusSelect } from "@/review/status";

import type { ReviewDocument, Submission, SubmissionKey } from "@/review/api";

/*
 * One document's review: findings above the text, the diff since the
 * previous round, the document rendered in review mode with its regions
 * wrapped, and a sidebar with the question cards, the annotations, the
 * status, and the per-document actions (DESIGN-0024 section 5).
 */

export interface DocumentActions {
  submit: (body: Submission) => Promise<void>;
  approve: (key: SubmissionKey) => Promise<void>;
  dismiss: (key: SubmissionKey) => Promise<void>;
}

function FrontmatterRows({ doc }: { doc: ReviewDocument }) {
  const fm = doc.inspect.frontmatter;
  if (fm === null) {
    return (
      <p className="text-xs text-destructive">
        This document has no frontmatter.
      </p>
    );
  }
  const rows: [string, string][] = [
    ["id", fm.id],
    ["author", fm.author],
    ["created", fm.created],
    ["path", doc.inspect.path],
  ];
  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-4 font-mono text-xs">
      {rows.map(([k, v]) => (
        <div key={k} className="contents">
          <dt className="text-muted-foreground uppercase">{k}</dt>
          <dd className="text-foreground">{v}</dd>
        </div>
      ))}
    </dl>
  );
}

export function DocumentReview({
  doc,
  draft,
  onDraft,
  actions,
  newSubmissionId,
  stale,
  onReload,
  theme,
}: {
  doc: ReviewDocument;
  draft: Draft;
  onDraft: (next: Draft) => void;
  actions: DocumentActions;
  newSubmissionId: () => string;
  /** Set when the last submission found the file changed on disk. */
  stale: string | null;
  onReload: () => void;
  /** The repository's html.theme, the document column's theme. */
  theme: string;
}) {
  const { inspect } = doc;
  const current = inspect.frontmatter?.status ?? "";
  const open = doc.state === "open";
  const [busy, setBusy] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  const docRef = useRef<HTMLDivElement>(null);

  const rendered = useQuery({
    queryKey: ["review-render", inspect.content_sha256, inspect.path],
    queryFn: () =>
      renderMarkdown(inspect.content, {
        review: true,
        regions: inspect.regions,
      }),
    staleTime: Infinity,
  });
  const comparison = useMemo(
    () =>
      doc.previous === null
        ? null
        : compareRounds(doc.previous, inspect.content),
    [doc.previous, inspect.content],
  );

  const [pending, clearPending] = useSelectionAnchor(docRef, inspect.headings);
  // A popover whose text box has words in it is held open, so a stray
  // click that changes the selection cannot throw the words away.
  const [held, setHeld] = useState<PendingSelection | null>(null);
  const shown = held ?? pending;
  const [writingDocument, setWritingDocument] = useState(false);
  const writing = held !== null || writingDocument;
  const closePopover = () => {
    setHeld(null);
    clearPending();
  };
  useAnnotationPaint(docRef, draft.annotations, rendered.data);
  useEffect(() => {
    if (docRef.current !== null && comparison !== null) {
      markChangedRegions(docRef.current, comparison.changed);
    }
  }, [comparison, rendered.data]);

  const key = (): SubmissionKey => ({
    round: doc.round,
    content_sha256: inspect.content_sha256,
    submission_id: newSubmissionId(),
  });
  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    try {
      await action();
    } finally {
      setBusy(false);
    }
  };
  const submit = () =>
    run(() =>
      actions.submit({
        ...key(),
        ...toRecordParts(draft, current, (a) =>
          resolveAnchor(a, inspect.content, inspect.regions),
        ),
      }),
    );
  const actionable = hasActionable(draft, current);
  const empty = isEmptyDraft(draft, current);
  const hint = writing
    ? "Add or cancel the comment you are writing first."
    : empty
      ? "Nothing to submit: annotate the document, or approve it."
      : null;

  return (
    <div className="grid grid-cols-[minmax(0,1fr)_340px] gap-8">
      <div className="min-w-0">
        <header className="mb-4">
          <p className="flex items-center gap-2 font-mono text-xs text-muted-foreground">
            {inspect.id} · round {doc.round_number}
            <StateBadge state={doc.state} />
          </p>
          <h1 className="mt-1 text-xl font-semibold text-foreground">
            {inspect.frontmatter?.title ?? inspect.path}
          </h1>
          <div className="mt-2 flex items-center gap-3">
            {current !== "" && <StatusPill status={current} />}
          </div>
          <div className="mt-3">
            <FrontmatterRows doc={doc} />
          </div>
        </header>

        {stale !== null && (
          <div
            role="alert"
            className="mb-4 rounded-lg border border-warning bg-card p-3 text-xs text-warning"
          >
            The document changed on disk since this round opened ({stale}). Your
            draft is kept; reload to review the new text before submitting.{" "}
            <ReviewButton size="sm" onClick={onReload}>
              Reload
            </ReviewButton>
          </div>
        )}

        <section aria-label="Validation" className="mb-4">
          <Findings
            findings={doc.findings}
            actions={draft.findings}
            onChange={(findings) => {
              onDraft({ ...draft, findings });
            }}
          />
        </section>

        {comparison !== null && (
          <div className="mb-4">
            <RoundDiff comparison={comparison} />
          </div>
        )}

        <div className="mb-4">
          <DocumentComment
            onAdd={(a) => {
              onDraft({ ...draft, annotations: [...draft.annotations, a] });
            }}
            onComposing={setWritingDocument}
          />
        </div>

        <DocSurface theme={theme}>
          <article ref={docRef} className="doc-prose" aria-label="Document">
            {rendered.data?.content}
          </article>
        </DocSurface>
        {shown !== null && open && (
          <SelectionPopover
            pending={shown}
            onCancel={closePopover}
            onComposing={(composing) => {
              setHeld(composing ? shown : null);
            }}
            onAdd={(a) => {
              onDraft({ ...draft, annotations: [...draft.annotations, a] });
              closePopover();
              document.getSelection()?.removeAllRanges();
            }}
          />
        )}
      </div>

      <aside aria-label="Review" className="flex flex-col gap-4">
        <QuestionCards
          questions={inspect.open_questions}
          answers={draft.questions}
          onChange={(questions) => {
            onDraft({ ...draft, questions });
          }}
        />
        <AnnotationList
          annotations={draft.annotations}
          onEdit={(id, patch) => {
            onDraft({
              ...draft,
              annotations: draft.annotations.map((a) =>
                a.id === id ? { ...a, ...patch } : a,
              ),
            });
          }}
          onRemove={(id) => {
            onDraft({
              ...draft,
              annotations: draft.annotations.filter((a) => a.id !== id),
            });
          }}
        />
        <StatusSelect
          statuses={inspect.statuses}
          current={current}
          value={draft.status}
          onChange={(status) => {
            onDraft({ ...draft, status });
          }}
        />
        {open ? (
          <div className="flex flex-wrap gap-2">
            <ReviewButton
              variant="primary"
              disabled={busy || writing || empty}
              title={hint ?? undefined}
              onClick={() => void submit()}
            >
              Submit
            </ReviewButton>
            <ReviewButton
              disabled={busy || writing || !canApprove(draft, current)}
              title={
                writing
                  ? (hint ?? undefined)
                  : actionable
                    ? "The draft holds changes; submit them or discard the draft"
                    : undefined
              }
              onClick={() => void run(() => actions.approve(key()))}
            >
              Approve
            </ReviewButton>
            {actionable && (
              <ReviewButton
                disabled={busy}
                onClick={() => {
                  setDiscarding(true);
                }}
              >
                Discard draft and approve
              </ReviewButton>
            )}
            <ReviewButton
              disabled={busy}
              onClick={() => void run(() => actions.dismiss(key()))}
            >
              Dismiss
            </ReviewButton>
            <ConfirmDialog
              open={discarding}
              onOpenChange={setDiscarding}
              title="Discard this draft and approve?"
              description="Nothing in the draft is sent: its answers, annotations, and status change are dropped."
              confirm="Discard and approve"
              onConfirm={() => void run(() => actions.approve(key()))}
            />
            {hint !== null && (
              <p
                data-review-hint
                className="w-full text-xs text-muted-foreground"
              >
                {hint}
              </p>
            )}
          </div>
        ) : (
          <p className="text-xs text-muted-foreground">
            This round is closed: {doc.state}.
          </p>
        )}
      </aside>
    </div>
  );
}
