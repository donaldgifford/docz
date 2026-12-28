import { Time } from "@donaldgifford/design-system/blocks/time";
import { Badge } from "@donaldgifford/design-system/components/badge";
import { Button } from "@donaldgifford/design-system/components/button";
import { createContext, use, type ComponentProps } from "react";
import { Link } from "react-router";

import { useIngestRepo } from "@/api/__generated__/docz-api";
import {
  actionFor,
  configUrl,
  count,
  isServed,
  isWorking,
  repoId,
} from "@/lib/adminRepos";
import { arr } from "@/lib/wire";

import type {
  AdminRepo,
  AdminRepoState,
} from "@/api/__generated__/docz-api.schemas";

/*
 * One repository on the ingest page (DESIGN-0031 §9): its name, state,
 * reason, and button. The table's cells and the narrow screen's cards
 * are both made of these.
 *
 * A message can quote the repository's own `.docz.yaml`, which anyone
 * with a push to it writes. It is a text node here, never markup.
 */

type BadgeVariant = ComponentProps<typeof Badge>["variant"];

/** A state in words; the colour only repeats them. */
const STATES = {
  not_ingested: { label: "Not ingested", variant: "info" },
  invalid_config: { label: "Invalid config", variant: "warning" },
  queued: { label: "Queued", variant: "pending" },
  running: { label: "Running", variant: "running" },
  ingested: { label: "Ingested", variant: "success" },
  failed: { label: "Failed", variant: "destructive" },
  not_visible: { label: "Not visible", variant: "outline" },
} as const satisfies Record<
  AdminRepoState,
  { label: string; variant: BadgeVariant }
>;

export function RepoState({ repo }: { repo: AdminRepo }) {
  const { label, variant } = STATES[repo.state];
  return <Badge variant={variant}>{label}</Badge>;
}

/** The repository's name, and what is unusual about it. */
export function RepoName({ repo }: { repo: AdminRepo }) {
  const id = repoId(repo);
  const labels = [
    repo.private && "private",
    repo.archived && "archived",
    repo.hidden && "hidden",
  ].filter((label) => label !== false);

  return (
    <div className="space-y-1">
      {isServed(repo) ? (
        <Link
          to={`/${id}`}
          className="block w-fit font-medium break-words text-primary hover:underline"
        >
          {id}
        </Link>
      ) : (
        <span className="block font-medium break-words">{id}</span>
      )}
      {labels.length > 0 && (
        <div className="flex flex-wrap gap-1">
          {labels.map((label) => (
            <Badge key={label} variant="outline">
              {label}
            </Badge>
          ))}
        </div>
      )}
      {repo.private && repo.public_read && (
        <p className="text-xs text-muted-foreground">
          Readable by everyone who can sign in
        </p>
      )}
    </div>
  );
}

/** The line a row shows before it is opened. */
function Summary({ repo }: { repo: AdminRepo }) {
  switch (repo.state) {
    case "queued":
      // Between attempts the message is why the last one failed.
      return repo.message === ""
        ? "Waiting for a worker."
        : `Trying again. ${repo.message}`;
    case "running":
      return "Being ingested now.";
    case "ingested":
      return (
        <>
          {repo.doc_count === 0
            ? "No documents found in the folders of its doc types"
            : count(repo.doc_count, "document")}
          , ingested{" "}
          <Time iso={repo.last_ingested_at ?? undefined} style="relative" />
        </>
      );
    default:
      return repo.message.split("\n", 1)[0] ?? "";
  }
}

/** Why the repository is in its state, and the whole of it on request. */
export function RepoWhy({ repo }: { repo: AdminRepo }) {
  const warnings = arr(repo.warnings);
  const settled = repo.state !== "ingested" && !isWorking(repo);

  return (
    <div className="space-y-1 text-sm">
      <p className="line-clamp-3 break-words">
        <Summary repo={repo} />
      </p>
      {settled && isServed(repo) && (
        <p className="text-muted-foreground">
          Still serving {count(repo.doc_count, "document")} from{" "}
          <Time iso={repo.last_ingested_at ?? undefined} style="date" />.
        </p>
      )}
      <details>
        <summary className="w-fit cursor-pointer rounded-sm text-xs text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none">
          Details
          <span className="sr-only"> of {repoId(repo)}</span>
          {warnings.length > 0 && ` · ${count(warnings.length, "warning")}`}
        </summary>
        <div className="mt-2 space-y-2 border-l pl-3">
          {repo.message !== "" && (
            <p className="break-words whitespace-pre-wrap">{repo.message}</p>
          )}
          {warnings.length > 0 && (
            <div>
              <p className="font-medium">Warnings</p>
              <ul className="list-disc pl-4 break-words">
                {warnings.map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
              </ul>
            </div>
          )}
          {repo.last_attempt_at !== null && (
            <p className="text-muted-foreground">
              Last ingest attempt <Time iso={repo.last_attempt_at} />
            </p>
          )}
          <a
            href={configUrl(repo)}
            target="_blank"
            rel="noreferrer"
            className="text-primary hover:underline"
          >
            .docz.yaml on GitHub
            <span className="sr-only"> (opens in a new tab)</span>
          </a>
        </div>
      </details>
    </div>
  );
}

/**
 * A button that keeps the focus while it is off. A `disabled` one drops
 * it, and a reader on the keyboard would be sent back to the top of the
 * page by the click that turned it off.
 */
export function ActionButton({
  className = "",
  ...props
}: ComponentProps<typeof Button>) {
  return (
    <Button
      variant="outline"
      focusableWhenDisabled
      className={`aria-disabled:cursor-not-allowed aria-disabled:opacity-50 ${String(className)}`}
      {...props}
    />
  );
}

export interface RepoActions {
  /** An ingest was accepted, and the list should be read again. */
  onQueued: (repo: AdminRepo) => Promise<void>;
  /** `what` did not happen, and the list may be out of date. */
  onError: (what: string, error: unknown) => void;
  /** Ask before removing it. */
  onRemove: (repo: AdminRepo) => void;
}

/**
 * The page's side of a row's button. A context and not a prop, because
 * the table's columns are one constant: columns built anew on each
 * render would remount every cell, and the focus would go with it.
 */
export const RepoActionsContext = createContext<RepoActions | null>(null);

export function RepoButton({ repo }: { repo: AdminRepo }) {
  const actions = use(RepoActionsContext);
  if (actions === null) {
    throw new Error("RepoButton rendered outside RepoActionsContext");
  }
  const id = repoId(repo);
  const ingest = useIngestRepo({
    mutation: {
      // Returned, so the button stays off until the new state is here.
      onSuccess: () => actions.onQueued(repo),
      onError: (error) => {
        actions.onError(`${id} could not be queued`, error);
      },
    },
  });
  const action = actionFor(repo);

  return (
    <ActionButton
      aria-label={`${action} ${id}`}
      disabled={ingest.isPending || isWorking(repo)}
      onClick={() => {
        if (action === "Remove") {
          actions.onRemove(repo);
        } else {
          ingest.mutate({ owner: repo.owner, name: repo.name });
        }
      }}
    >
      {action}
    </ActionButton>
  );
}
