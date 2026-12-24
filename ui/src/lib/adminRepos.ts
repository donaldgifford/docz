import type {
  AdminRepo,
  AdminRepoList,
  AdminRepoState,
} from "@/api/__generated__/docz-api.schemas";
import { arr } from "@/lib/wire";

/*
 * What the ingest page makes of docz-api's answer (DESIGN-0031 §3, §9),
 * apart from how it is drawn: which repositories need attention, what
 * may be done with one, and whether anything is still moving.
 */

/** "owner/name", the key a repository goes by on the page. */
export function repoId(repo: Pick<AdminRepo, "owner" | "name">): string {
  return `${repo.owner}/${repo.name}`;
}

export type RepoFilter = "attention" | "all";

/** The query parameter the filter is kept in; absent is "attention". */
export const FILTER_PARAM = "show";

/** Reads the filter from the URL. Anything but "all" is the default. */
export function parseFilter(params: URLSearchParams): RepoFilter {
  return params.get(FILTER_PARAM) === "all" ? "all" : "attention";
}

const NEEDS_ATTENTION: ReadonlySet<AdminRepoState> = new Set([
  "not_ingested",
  "invalid_config",
  "failed",
  "not_visible",
]);

export function needsAttention(repo: AdminRepo): boolean {
  return NEEDS_ATTENTION.has(repo.state);
}

/**
 * How long a queued or running ingest is taken at its word. A job lost
 * with its queue leaves its row where it was, and without a limit the
 * button would stay off, and the page would go on asking, for good.
 */
const STALE_AFTER_MS = 60 * 60 * 1000;

/** Whether an ingest of the repository is on its way or under way. */
export function isWorking(repo: AdminRepo, now = Date.now()): boolean {
  if (repo.state !== "queued" && repo.state !== "running") {
    return false;
  }
  const since = Date.parse(repo.updated_at ?? "");
  return Number.isNaN(since) || now - since < STALE_AFTER_MS;
}

/** Whether to ask again soon: a check or an ingest has not ended. */
export function isUnsettled(list: AdminRepoList, now = Date.now()): boolean {
  return (
    list.check?.status === "running" ||
    arr(list.repos).some((repo) => isWorking(repo, now))
  );
}

export type RepoAction = "Ingest" | "Retry" | "Re-ingest" | "Remove";

/**
 * The one thing to do with a repository in its state. A queued or
 * running one keeps the action it will have next, and the page turns
 * that off while isWorking.
 */
export function actionFor(repo: AdminRepo): RepoAction {
  switch (repo.state) {
    case "not_ingested":
      return "Ingest";
    case "invalid_config":
    case "failed":
      return "Retry";
    case "not_visible":
      return "Remove";
    case "ingested":
      return "Re-ingest";
    case "queued":
    case "running":
      return repo.registered ? "Re-ingest" : "Ingest";
  }
}

/** Whether readers can open the repository in docz now. */
export function isServed(repo: AdminRepo): boolean {
  return repo.registered && !repo.hidden;
}

/** `.docz.yaml` on GitHub, on whatever the default branch is. */
export function configUrl(repo: AdminRepo): string {
  const owner = encodeURIComponent(repo.owner);
  const name = encodeURIComponent(repo.name);
  return `https://github.com/${owner}/${name}/blob/HEAD/.docz.yaml`;
}

/** "1 document", "2 documents". */
export function count(n: number, one: string, many = `${one}s`): string {
  return `${String(n)} ${n === 1 ? one : many}`;
}
