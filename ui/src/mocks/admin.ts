import { http, HttpResponse } from "msw";

import type {
  AdminRepo,
  AdminRepoList,
  RepoCheck,
} from "@/api/__generated__/docz-api.schemas";

/*
 * The ingest page's mock data (DESIGN-0031 §9): a repository in each of
 * the seven states, a check in each of its own, and a small docz-api
 * that moves between them. adminHandlers() holds state, so each caller
 * (a test, the browser worker) makes its own.
 */

function repo(name: string, over: Partial<AdminRepo>): AdminRepo {
  return {
    owner: "acme",
    name,
    state: "ingested",
    registered: false,
    visible: true,
    hidden: false,
    private: false,
    archived: false,
    reason: "",
    message: "",
    warnings: [],
    public_read: true,
    doc_count: 0,
    last_ingested_at: null,
    last_attempt_at: null,
    checked_at: "2026-12-10T09:00:00Z",
    updated_at: "2026-12-10T09:00:00Z",
    ...over,
  };
}

const NEVER_INGESTED =
  "Has a valid docz config, and docz-api has never ingested it. It was probably added to the GitHub App before it had one. Ingest it to bring it in.";

/** One repository per state, under the name the tests find it by. */
export const DEMO_ADMIN_REPOS = {
  docs: repo("docs", {
    registered: true,
    doc_count: 12,
    last_ingested_at: "2026-12-09T10:00:00Z",
    last_attempt_at: "2026-12-09T10:00:00Z",
    private: true,
  }),
  site: repo("site", {
    state: "failed",
    registered: true,
    reason: "github_unavailable",
    message: "GitHub did not answer.",
    doc_count: 7,
    last_ingested_at: "2026-12-03T10:00:00Z",
    last_attempt_at: "2026-12-09T11:00:00Z",
  }),
  moved: repo("moved", {
    state: "not_visible",
    registered: true,
    visible: false,
    hidden: true,
    reason: "removed",
    message:
      "This repository was removed from the GitHub App. docz hides it from readers and keeps its last ingest.",
    doc_count: 3,
    last_ingested_at: "2026-12-03T10:00:00Z",
  }),
  waiting: repo("waiting", {
    state: "queued",
    registered: true,
    doc_count: 1,
    last_ingested_at: "2026-12-01T10:00:00Z",
  }),
  busy: repo("busy", { state: "running" }),
  widgets: repo("widgets", {
    state: "not_ingested",
    reason: "never_ingested",
    message: NEVER_INGESTED,
    warnings: ['config declares non-built-in type "plan" (typo?)'],
  }),
  gadgets: repo("gadgets", {
    state: "not_ingested",
    reason: "never_ingested",
    message: NEVER_INGESTED,
    private: true,
    archived: true,
  }),
  secret: repo("secret", {
    state: "invalid_config",
    reason: "access_missing",
    message:
      "This repository is private and its .docz.yaml does not say who may read it. Add an access: block that names a scope:\n\naccess:\n  scopes:\n    - public:read",
    private: true,
    public_read: false,
  }),
} as const satisfies Record<string, AdminRepo>;

const RUNNING_CHECK: RepoCheck = {
  id: 7,
  status: "running",
  requested_by: "octocat",
  started_at: "2026-12-10T09:00:00Z",
  finished_at: null,
  message: "",
  counts: { visible: 0, registered: 0, probed: 0, with_config: 0, errors: 0 },
};

const COUNTS = {
  visible: 217,
  registered: 7,
  probed: 210,
  with_config: 68,
  errors: 0,
};

/** A check in each of its four states; no check at all is `null`. */
export const DEMO_CHECKS = {
  running: RUNNING_CHECK,
  succeeded: {
    ...RUNNING_CHECK,
    status: "succeeded",
    finished_at: "2026-12-10T09:00:08Z",
    counts: COUNTS,
  },
  partial: {
    ...RUNNING_CHECK,
    status: "partial",
    finished_at: "2026-12-10T09:00:08Z",
    message: "1 repository could not be read.",
    counts: { ...COUNTS, errors: 1 },
  },
  failed: {
    ...RUNNING_CHECK,
    status: "failed",
    finished_at: "2026-12-10T09:00:08Z",
    message: "GitHub refused the request (401).",
  },
} as const satisfies Record<RepoCheck["status"], RepoCheck>;

/** What a check finds: the repositories docz-api has never ingested. */
const MISSED: ReadonlySet<string> = new Set(["widgets", "gadgets", "secret"]);

/**
 * docz-api's five admin endpoints. It starts with no check run and only
 * the repositories it has ingested. A check, and an ingest, end `takes`
 * milliseconds after they were asked for.
 */
export function adminHandlers({ takes = 500 }: { takes?: number } = {}) {
  let check: RepoCheck | null = null;
  let checkEnds = 0;
  const repos = new Map<string, AdminRepo>();
  const ingestEnds = new Map<string, number>();
  for (const demo of [
    DEMO_ADMIN_REPOS.docs,
    DEMO_ADMIN_REPOS.site,
    DEMO_ADMIN_REPOS.moved,
  ]) {
    repos.set(demo.name, demo);
  }

  /** Ends whatever is due, as the worker would have by now. */
  function settle(): void {
    const now = Date.now();
    const at = new Date(now).toISOString();
    if (check?.status === "running" && now >= checkEnds) {
      check = {
        ...DEMO_CHECKS.succeeded,
        started_at: check.started_at,
        finished_at: at,
      };
      for (const demo of Object.values(DEMO_ADMIN_REPOS)) {
        if (MISSED.has(demo.name) && !repos.has(demo.name)) {
          repos.set(demo.name, demo);
        }
      }
    }
    for (const [name, ends] of ingestEnds) {
      const found = repos.get(name);
      if (found !== undefined && now >= ends) {
        ingestEnds.delete(name);
        repos.set(
          name,
          found.public_read
            ? {
                ...found,
                state: "ingested",
                registered: true,
                hidden: false,
                reason: "",
                message: "",
                doc_count: Math.max(found.doc_count, 4),
                last_ingested_at: at,
                last_attempt_at: at,
                updated_at: at,
              }
            : { ...DEMO_ADMIN_REPOS.secret, last_attempt_at: at },
        );
      }
    }
  }

  function queue(found: AdminRepo): AdminRepo {
    const now = Date.now();
    const queued: AdminRepo = {
      ...found,
      state: "queued",
      reason: "",
      message: "",
      updated_at: new Date(now).toISOString(),
    };
    repos.set(found.name, queued);
    ingestEnds.set(found.name, now + takes);
    return queued;
  }

  const notFound = () =>
    HttpResponse.json({ error: "repository not found" }, { status: 404 });

  return [
    http.get("*/api/v1/admin/repos", () => {
      settle();
      const list: AdminRepoList = {
        check,
        repos: [...repos.values()].sort((a, b) => a.name.localeCompare(b.name)),
      };
      return HttpResponse.json(list);
    }),

    http.post("*/api/v1/admin/repos/check", () => {
      settle();
      if (check?.status !== "running") {
        const now = Date.now();
        check = { ...RUNNING_CHECK, started_at: new Date(now).toISOString() };
        checkEnds = now + takes;
      }
      return HttpResponse.json(check, { status: 202 });
    }),

    http.post("*/api/v1/admin/repos/ingest", () => {
      settle();
      const ready = [...repos.values()].filter(
        ({ state }) => state === "not_ingested",
      );
      ready.forEach(queue);
      return HttpResponse.json({ queued: ready.length }, { status: 202 });
    }),

    http.post("*/api/v1/admin/repos/:owner/:name/ingest", ({ params }) => {
      settle();
      const found = repos.get(String(params.name));
      return found === undefined
        ? notFound()
        : HttpResponse.json(queue(found), { status: 202 });
    }),

    http.delete("*/api/v1/admin/repos/:owner/:name", ({ params }) => {
      const found = repos.get(String(params.name));
      if (found === undefined) {
        return notFound();
      }
      if (found.state !== "not_visible") {
        return HttpResponse.json(
          {
            error:
              "only a repository the GitHub App can no longer see can be removed",
          },
          { status: 409 },
        );
      }
      repos.delete(found.name);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}
