import {
  DataTable,
  dataTableColumns,
} from "@donaldgifford/design-system/blocks/data-table";
import { PageHeader } from "@donaldgifford/design-system/blocks/page-header";
import { SegmentedControl } from "@donaldgifford/design-system/blocks/segmented-control";
import { Time } from "@donaldgifford/design-system/blocks/time";
import {
  Card,
  CardContent,
} from "@donaldgifford/design-system/components/card";
import { useMediaQuery } from "@donaldgifford/design-system/hooks/use-media-query";
import { useQueryClient } from "@tanstack/react-query";
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useSearchParams } from "react-router";

import {
  getListAdminReposQueryKey,
  useIngestAllRepos,
  useListAdminRepos,
  useRemoveRepo,
  useStartRepoCheck,
} from "@/api/__generated__/docz-api";
import { ForbiddenError, SessionRequiredError } from "@/api/fetcher";
import {
  ActionButton,
  RepoActionsContext,
  RepoButton,
  RepoName,
  RepoState,
  RepoWhy,
  type RepoActions,
} from "@/components/admin-repo-parts";
import { ConfirmDialog } from "@/components/confirm-dialog";
import {
  EmptyPanel,
  ErrorPanel,
  ForbiddenPanel,
  SessionRequiredRedirect,
  Skeleton,
} from "@/components/query-states";
import {
  count,
  FILTER_PARAM,
  isUnsettled,
  isWorking,
  needsAttention,
  parseFilter,
  repoId,
  type RepoFilter,
} from "@/lib/adminRepos";
import { arr } from "@/lib/wire";

import type {
  AdminRepo,
  RepoCheck,
} from "@/api/__generated__/docz-api.schemas";

/*
 * /admin/repos (DESIGN-0031 §9): every repository with a docz config,
 * where its ingest stands, and the button that moves it on. For admins;
 * the sidebar draws its entry for nobody else, and docz-api answers 403
 * to a reader who types the address.
 *
 * Nothing here starts a check but the button.
 */

/** How often to ask again while a check or an ingest is under way. */
const POLL_MS = 2_000;

/** Below the design system's own mobile breakpoint, cards. */
const NARROW = "(max-width: 767px)";

const NO_REPOS: readonly AdminRepo[] = [];

const column = dataTableColumns<AdminRepo>();

const COLUMNS = column.columns([
  column.accessor(repoId, {
    id: "repo",
    header: "Repository",
    meta: { className: "whitespace-normal align-top" },
    cell: ({ row }) => <RepoName repo={row.original} />,
  }),
  column.accessor("state", {
    header: "State",
    meta: { className: "align-top" },
    cell: ({ row }) => <RepoState repo={row.original} />,
  }),
  column.accessor("message", {
    header: "Why",
    meta: { className: "whitespace-normal align-top" },
    cell: ({ row }) => <RepoWhy repo={row.original} />,
  }),
  column.display({
    id: "action",
    header: "Action",
    meta: { className: "align-top" },
    cell: ({ row }) => <RepoButton repo={row.original} />,
  }),
]);

/** A finished check in one sentence, for the page and a screen reader. */
function checkResult({ status, message, counts }: RepoCheck): string {
  if (status === "failed") {
    return `The check failed. ${message}`;
  }
  const found = [
    `${String(counts.visible)} visible to the GitHub App`,
    `${String(counts.registered)} already ingested`,
    `${String(counts.with_config)} more with a docz config`,
    count(counts.errors, "error"),
  ].join(", ");
  return status === "partial"
    ? `The check finished with parts missing: ${found}. ${message}`
    : `The check finished: ${found}.`;
}

function LastCheck({ check }: { check: RepoCheck | null }) {
  if (check === null) {
    return (
      <p>
        A check has not been run yet. This list holds what docz-api already
        knows.
      </p>
    );
  }
  if (check.status === "running") {
    return (
      <p>
        Checking what the GitHub App can see, started{" "}
        <Time iso={check.started_at} style="relative" /> by {check.requested_by}
        .
      </p>
    );
  }
  return (
    <p>
      Last check{" "}
      <Time iso={check.finished_at ?? check.started_at} style="relative" /> by{" "}
      {check.requested_by}. {checkResult(check)}
    </p>
  );
}

interface Notice {
  tone: "status" | "alert";
  text: string;
  /** When ingests were queued. The notice goes once they have ended. */
  queuedAt?: number;
}

/**
 * What the last click did. The status region is always in the page, so
 * a screen reader is already listening when the text arrives.
 */
function NoticeLine({ notice }: { notice: Notice | null }) {
  return (
    <>
      <p role="status" className="text-sm text-muted-foreground empty:hidden">
        {notice?.tone === "status" ? notice.text : ""}
      </p>
      {notice?.tone === "alert" && (
        <p
          role="alert"
          className="rounded-lg border border-destructive/40 bg-destructive/10 px-3.5 py-2.5 text-sm"
        >
          {notice.text}
        </p>
      )}
    </>
  );
}

/**
 * The repositories, as a table or as cards. When a row that held the
 * focus goes (its ingest was queued, and it no longer needs attention),
 * the focus moves to the list and not to the top of the page.
 */
function RepoList({
  repos,
  empty,
}: {
  repos: readonly AdminRepo[];
  empty: ReactNode;
}) {
  const narrow = useMediaQuery(NARROW);
  const list = useRef<HTMLElement>(null);
  const focused = useRef(false);

  useEffect(() => {
    // A removed element fires no blur, so `focused` still stands.
    if (focused.current && document.activeElement === document.body) {
      list.current?.focus();
    }
  }, [repos]);

  return (
    <section
      ref={list}
      tabIndex={-1}
      aria-label="Repositories"
      // The table is the page: it grows, and the page scrolls.
      className="mb-16 rounded-md outline-none [--table-max-h:none] focus-visible:ring-2 focus-visible:ring-ring"
      onFocus={() => {
        focused.current = true;
      }}
      onBlur={() => {
        focused.current = false;
      }}
    >
      {repos.length === 0 ? (
        empty
      ) : narrow ? (
        <ul className="space-y-3">
          {repos.map((repo) => (
            <Card key={repoId(repo)} render={<li />}>
              <CardContent className="flex items-start justify-between gap-3">
                <RepoName repo={repo} />
                <RepoState repo={repo} />
              </CardContent>
              <CardContent className="space-y-3">
                <RepoWhy repo={repo} />
                <RepoButton repo={repo} />
              </CardContent>
            </Card>
          ))}
        </ul>
      ) : (
        <DataTable
          label="Repositories with a docz config"
          columns={COLUMNS}
          data={repos}
          getRowId={repoId}
          sortable={false}
        />
      )}
    </section>
  );
}

function Empty({ filter, checked }: { filter: RepoFilter; checked: boolean }) {
  if (filter === "attention") {
    return (
      <EmptyPanel
        title="Nothing needs attention"
        description={
          checked
            ? "Every repository docz-api knows of is ingested or on its way."
            : "Check for missed repositories to find any that docz-api never heard about."
        }
      />
    );
  }
  return (
    <EmptyPanel
      title="No repositories yet"
      description="docz-api knows of no repository with a docz config."
    />
  );
}

/** The dialog's text for "Ingest all", with what it makes readable. */
function ingestAllText(ready: readonly AdminRepo[]): string {
  const shared = ready.filter((repo) => repo.private && repo.public_read);
  const text =
    "Each one has a valid docz config and is not in docz now. Repositories that need a fix first are left out.";
  return shared.length === 0
    ? text
    : `${text} ${count(shared.length, "private repository", "private repositories")} among them will be readable by everyone who can sign in.`;
}

function removeText(repo: AdminRepo): string {
  return `This deletes ${count(repo.doc_count, "document")} and the rest of its last ingest from docz. Nothing on GitHub changes.`;
}

function Page({
  children,
  actions,
}: {
  children: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <main className="mx-auto w-full max-w-[940px] px-5">
      <PageHeader
        className="px-0"
        title="Ingest status"
        description="Every repository with a docz config, and whether docz has ingested it."
        actions={actions}
      />
      {children}
    </main>
  );
}

export function Component() {
  const queryClient = useQueryClient();
  const [params, setParams] = useSearchParams();
  const [notice, setNotice] = useState<Notice | null>(null);
  const [askIngestAll, setAskIngestAll] = useState(false);
  // The repository stays while its dialog closes, so the text does too.
  const [removing, setRemoving] = useState<AdminRepo | null>(null);
  const [askRemove, setAskRemove] = useState(false);
  // The check this page saw running, or started: its end is announced.
  const [watched, setWatched] = useState<number | null>(null);

  const query = useListAdminRepos({
    query: {
      staleTime: 0,
      // Off once nothing is moving, and TanStack Query skips it while
      // the tab is hidden.
      refetchInterval: ({ state }) =>
        state.data?.status === 200 && isUnsettled(state.data.data)
          ? POLL_MS
          : false,
    },
  });
  const list = query.data?.status === 200 ? query.data.data : undefined;
  const check = list?.check ?? null;
  const repos = list === undefined ? NO_REPOS : arr(list.repos);

  if (check?.status === "running" && watched !== check.id) {
    setWatched(check.id);
  }

  const refresh = useCallback(
    () =>
      queryClient.invalidateQueries({ queryKey: getListAdminReposQueryKey() }),
    [queryClient],
  );
  const actions = useMemo<RepoActions>(
    () => ({
      onQueued: (repo) => {
        setNotice({
          tone: "status",
          text: `${repoId(repo)} is queued.`,
          queuedAt: Date.now(),
        });
        return refresh();
      },
      onError: (what, error) => {
        const why = error instanceof Error ? error.message : "request failed";
        setNotice({ tone: "alert", text: `${what}: ${why}` });
        // The list is what was out of date when the answer is a 409.
        void refresh();
      },
      onRemove: (repo) => {
        setRemoving(repo);
        setAskRemove(true);
      },
    }),
    [refresh],
  );

  const startCheck = useStartRepoCheck({
    mutation: {
      onSuccess: ({ data }) => {
        setNotice(null);
        if ("id" in data) {
          setWatched(data.id);
        }
        return refresh();
      },
      onError: (error) => {
        actions.onError("The check could not be started", error);
      },
    },
  });
  const ingestAll = useIngestAllRepos({
    mutation: {
      onSuccess: ({ data }) => {
        const queued = "queued" in data ? data.queued : 0;
        setNotice({
          tone: "status",
          text: `${count(queued, "repository is", "repositories are")} queued.`,
          queuedAt: Date.now(),
        });
        return refresh();
      },
      onError: (error) => {
        actions.onError("Not every repository could be queued", error);
      },
    },
  });
  const remove = useRemoveRepo({
    mutation: {
      onSuccess: (_, { owner, name }) => {
        setNotice({
          tone: "status",
          text: `${repoId({ owner, name })} was removed.`,
        });
        return refresh();
      },
      onError: (error, { owner, name }) => {
        actions.onError(`${repoId({ owner, name })} was not removed`, error);
      },
    },
  });

  if (query.error instanceof SessionRequiredError) {
    return <SessionRequiredRedirect />;
  }
  if (query.error instanceof ForbiddenError) {
    return (
      <Page>
        <ForbiddenPanel description="Only a docz administrator can see the ingest status." />
      </Page>
    );
  }
  if (list === undefined) {
    return (
      <Page>
        {query.isError ? (
          <ErrorPanel
            error={query.error}
            onRetry={() => {
              void query.refetch();
            }}
          />
        ) : (
          <div
            aria-hidden
            data-testid="admin-repos-skeleton"
            className="space-y-3"
          >
            {Array.from({ length: 5 }, (_, i) => (
              <Skeleton key={i} className="h-14" />
            ))}
          </div>
        )}
      </Page>
    );
  }

  const filter = parseFilter(params);
  const attention = repos.filter(needsAttention);
  const shown = filter === "all" ? repos : attention;
  const ready = repos.filter((repo) => repo.state === "not_ingested");
  const checking = startCheck.isPending || check?.status === "running";
  // A list read after the click, with nothing left to wait for.
  const noticeOver =
    notice?.queuedAt !== undefined &&
    query.dataUpdatedAt > notice.queuedAt &&
    !repos.some((repo) => isWorking(repo));
  const ended =
    check !== null && check.status !== "running" && check.id === watched;

  return (
    <RepoActionsContext value={actions}>
      <Page
        actions={
          <ActionButton
            variant="default"
            disabled={checking}
            onClick={() => {
              startCheck.mutate();
            }}
          >
            {checking ? "Checking…" : "Check for missed"}
          </ActionButton>
        }
      >
        <div className="mb-4 space-y-3">
          <div className="text-sm text-muted-foreground">
            <LastCheck check={check} />
          </div>
          <p role="status" className="sr-only">
            {ended ? checkResult(check) : ""}
          </p>
          <NoticeLine
            notice={
              query.isError
                ? {
                    tone: "alert",
                    text: "This list could not be refreshed, so it may be out of date.",
                  }
                : noticeOver
                  ? null
                  : notice
            }
          />
          <div className="flex flex-wrap items-center justify-between gap-3">
            <SegmentedControl<RepoFilter>
              label="Which repositories to show"
              value={filter}
              onValueChange={(next) => {
                setParams(
                  (now) => {
                    const search = new URLSearchParams(now);
                    if (next === "all") {
                      search.set(FILTER_PARAM, next);
                    } else {
                      search.delete(FILTER_PARAM);
                    }
                    return search;
                  },
                  { replace: true },
                );
              }}
              options={[
                {
                  value: "attention",
                  label: `Needs attention ${String(attention.length)}`,
                },
                { value: "all", label: `All ${String(repos.length)}` },
              ]}
            />
            <ActionButton
              disabled={ready.length === 0 || ingestAll.isPending}
              onClick={() => {
                setAskIngestAll(true);
              }}
            >
              Ingest all ready {ready.length}
            </ActionButton>
          </div>
        </div>

        <RepoList
          repos={shown}
          empty={<Empty filter={filter} checked={check !== null} />}
        />

        <ConfirmDialog
          open={askIngestAll}
          onOpenChange={setAskIngestAll}
          title={`Ingest ${count(ready.length, "repository", "repositories")}?`}
          description={ingestAllText(ready)}
          confirm="Ingest all"
          onConfirm={() => {
            ingestAll.mutate();
          }}
        />
        {removing !== null && (
          <ConfirmDialog
            open={askRemove}
            onOpenChange={setAskRemove}
            title={`Remove ${repoId(removing)}?`}
            description={removeText(removing)}
            confirm="Remove"
            onConfirm={() => {
              remove.mutate({ owner: removing.owner, name: removing.name });
            }}
          />
        )}
      </Page>
    </RepoActionsContext>
  );
}
