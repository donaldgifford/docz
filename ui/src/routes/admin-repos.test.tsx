import { QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { AdminRepo } from "@/api/__generated__/docz-api.schemas";
import { createQueryClient } from "@/app/query-client";
import { routes } from "@/app/router";
import { adminHandlers, DEMO_ADMIN_REPOS, DEMO_CHECKS } from "@/mocks/admin";
import { server } from "@/test/server";

import type { AdminRepoList } from "@/api/__generated__/docz-api.schemas";

const LIST = "*/api/v1/admin/repos";
const PAGE = "/admin/repos";
const ALL = Object.values(DEMO_ADMIN_REPOS);

function mountAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  render(
    // The app's own client, so its rule on retries is what is tested.
    <QueryClientProvider client={createQueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return { router, user: userEvent.setup() };
}

/** Answers the list with one fixed body. */
function serve({ check = null, repos = [] }: Partial<AdminRepoList>): void {
  server.use(http.get(LIST, () => HttpResponse.json({ check, repos })));
}

/** An ingest that began just now, so the page believes it. */
function fresh(repo: AdminRepo): AdminRepo {
  return { ...repo, updated_at: new Date().toISOString() };
}

async function rowOf(name: string): Promise<HTMLElement> {
  const cell = await screen.findByText(`acme/${name}`);
  const row = cell.closest("tr");
  if (row === null) {
    throw new Error(`acme/${name} is not in a table row`);
  }
  return row;
}

async function heading(): Promise<void> {
  await screen.findByRole(
    "heading",
    { level: 1, name: "Ingest status" },
    { timeout: 10_000 },
  );
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe("who sees the ingest page", () => {
  function signIn(scopes: string[], provider = "github") {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({
          provider,
          subject: "1",
          via: provider === "none" ? "anonymous" : "cookie",
          scopes,
          login: "octocat",
        }),
      ),
    );
  }

  it("has a sidebar entry for an admin", async () => {
    signIn(["docz:admin", "public:read"]);
    mountAt("/repos");
    expect(
      await screen.findByRole("link", { name: "Ingest status" }),
    ).toHaveAttribute("href", PAGE);
  });

  it("has one when nobody signs in, and so everyone is an admin", async () => {
    signIn(["docz:admin"], "none");
    mountAt("/repos");
    expect(
      await screen.findByRole("link", { name: "Ingest status" }),
    ).toBeInTheDocument();
  });

  it("has none for a reader", async () => {
    signIn(["public:read"]);
    mountAt("/repos");
    await screen.findByRole("button", { name: "Account: octocat" });
    expect(
      screen.queryByRole("link", { name: "Ingest status" }),
    ).not.toBeInTheDocument();
  });

  it("refuses a reader who types the address, without a login", async () => {
    let asked = 0;
    server.use(
      http.get(LIST, () => {
        asked += 1;
        return HttpResponse.json({ error: "forbidden" }, { status: 403 });
      }),
    );
    const { router } = mountAt(PAGE);
    expect(
      await screen.findByText("You don't have access to this page"),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(PAGE);
    expect(asked).toBe(1);
  });

  it("sends a signed-out visitor to the login page", async () => {
    server.use(
      http.get(LIST, () =>
        HttpResponse.json({ error: "session required" }, { status: 401 }),
      ),
    );
    const { router } = mountAt(PAGE);
    await waitFor(() => {
      expect(router.state.location.pathname).toBe("/login");
    });
  });
});

describe("the list", () => {
  it("says every state in words, with its button", async () => {
    serve({
      check: DEMO_CHECKS.succeeded,
      repos: ALL.map((repo) =>
        repo.state === "queued" || repo.state === "running"
          ? fresh(repo)
          : repo,
      ),
    });
    mountAt(`${PAGE}?show=all`);
    await heading();

    for (const [name, state, action, enabled] of [
      ["widgets", "Not ingested", "Ingest", true],
      ["secret", "Invalid config", "Retry", true],
      ["site", "Failed", "Retry", true],
      ["moved", "Not visible", "Remove", true],
      ["docs", "Ingested", "Re-ingest", true],
      ["waiting", "Queued", "Re-ingest", false],
      ["busy", "Running", "Ingest", false],
    ] as const) {
      const row = within(await rowOf(name));
      expect(row.getByText(state)).toBeInTheDocument();
      const button = row.getByRole("button", {
        name: `${action} acme/${name}`,
      });
      if (enabled) {
        expect(button).not.toHaveAttribute("aria-disabled", "true");
      } else {
        expect(button).toHaveAttribute("aria-disabled", "true");
      }
    }
  });

  it("labels private, archived, hidden, and readable by everyone", async () => {
    serve({ repos: ALL });
    mountAt(`${PAGE}?show=all`);

    const gadgets = within(await rowOf("gadgets"));
    expect(gadgets.getByText("private")).toBeInTheDocument();
    expect(gadgets.getByText("archived")).toBeInTheDocument();
    expect(
      gadgets.getByText("Readable by everyone who can sign in"),
    ).toBeInTheDocument();
    expect(within(await rowOf("moved")).getByText("hidden")).toBeVisible();
    expect(
      within(await rowOf("secret")).queryByText(/Readable by everyone/),
    ).not.toBeInTheDocument();
    // Only what readers can open is a link to it.
    expect(screen.getByRole("link", { name: "acme/docs" })).toHaveAttribute(
      "href",
      "/acme/docs",
    );
    expect(
      screen.queryByRole("link", { name: "acme/moved" }),
    ).not.toBeInTheDocument();
  });

  it("says that a failed repository still serves its last ingest", async () => {
    serve({ repos: [DEMO_ADMIN_REPOS.site] });
    mountAt(PAGE);
    expect(
      within(await rowOf("site")).getByText(/Still serving 7 documents from/),
    ).toBeInTheDocument();
  });

  it("says why an ingested one has no documents", async () => {
    serve({ repos: [{ ...DEMO_ADMIN_REPOS.docs, doc_count: 0 }] });
    mountAt(`${PAGE}?show=all`);
    expect(await rowOf("docs")).toHaveTextContent(
      /No documents found in the folders of its doc types, ingested/,
    );
  });

  it("says that a queued one is trying again, and why", async () => {
    const { waiting } = DEMO_ADMIN_REPOS;
    serve({
      repos: [fresh({ ...waiting, message: "GitHub did not answer." })],
    });
    mountAt(`${PAGE}?show=all`);
    expect(
      await screen.findByText("Trying again. GitHub did not answer."),
    ).toBeInTheDocument();
  });

  it("opens a row to its message, its warnings, and its config", async () => {
    const markup = '<img src="x" onerror="alert(1)">';
    serve({
      repos: [
        {
          ...DEMO_ADMIN_REPOS.widgets,
          state: "invalid_config",
          message: `line one\n${markup}`,
        },
      ],
    });
    const { user } = mountAt(PAGE);
    const row = within(await rowOf("widgets"));
    await user.click(row.getByText(/^Details/));

    expect(row.getByText(/1 warning/)).toBeInTheDocument();
    expect(row.getByText(/non-built-in type "plan"/)).toBeVisible();
    expect(
      row.getByRole("link", { name: /\.docz\.yaml on GitHub/ }),
    ).toHaveAttribute(
      "href",
      "https://github.com/acme/widgets/blob/HEAD/.docz.yaml",
    );
    // The config's own text is text.
    expect(row.getByText(/<img src="x"/)).toBeVisible();
    expect(document.querySelector('img[src="x"]')).toBeNull();
  });

  it("starts on what needs attention and keeps the filter in the URL", async () => {
    serve({ repos: ALL });
    const { router, user } = mountAt(PAGE);
    await rowOf("widgets");
    expect(screen.queryByText("acme/docs")).not.toBeInTheDocument();
    expect(screen.queryByText("acme/waiting")).not.toBeInTheDocument();

    await user.click(screen.getByRole("tab", { name: "All 8" }));
    await rowOf("docs");
    expect(router.state.location.search).toBe("?show=all");

    await user.click(screen.getByRole("tab", { name: "Needs attention 5" }));
    await waitFor(() => {
      expect(screen.queryByText("acme/docs")).not.toBeInTheDocument();
    });
    expect(router.state.location.search).toBe("");
  });

  it("says so when nothing needs attention", async () => {
    serve({ check: DEMO_CHECKS.succeeded, repos: [DEMO_ADMIN_REPOS.docs] });
    mountAt(PAGE);
    expect(
      await screen.findByText("Nothing needs attention"),
    ).toBeInTheDocument();
  });

  it("is a card for each repository on a narrow screen", async () => {
    const wide = window.matchMedia;
    vi.spyOn(window, "matchMedia").mockImplementation((query) => {
      const list = wide(query);
      return query === "(max-width: 767px)"
        ? Object.defineProperty(list, "matches", { value: true })
        : list;
    });
    serve({ repos: ALL });
    mountAt(PAGE);
    const card = (await screen.findByText("acme/widgets")).closest("li");
    expect(card).not.toBeNull();
    expect(
      within(card as HTMLElement).getByRole("button", {
        name: "Ingest acme/widgets",
      }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("table")).not.toBeInTheDocument();
  });

  it("offers another try when it cannot be read", async () => {
    server.use(
      http.get(LIST, () =>
        HttpResponse.json({ error: "bad request" }, { status: 400 }),
      ),
    );
    const { user } = mountAt(PAGE);
    const retry = await screen.findByRole("button", { name: /retry/i });
    serve({ repos: ALL });
    await user.click(retry);
    await rowOf("widgets");
  });
});

describe("the check", () => {
  it("says none has been run, and does not run one", async () => {
    let started = false;
    serve({ repos: [DEMO_ADMIN_REPOS.site] });
    server.use(
      http.post("*/api/v1/admin/repos/check", () => {
        started = true;
        return HttpResponse.json(DEMO_CHECKS.running, { status: 202 });
      }),
    );
    mountAt(PAGE);
    expect(
      await screen.findByText(/A check has not been run yet/),
    ).toBeInTheDocument();
    await rowOf("site");
    expect(started).toBe(false);
  });

  it("cannot be started again while one runs", async () => {
    serve({ check: DEMO_CHECKS.running, repos: ALL });
    mountAt(PAGE);
    expect(
      await screen.findByRole("button", { name: "Checking…" }),
    ).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByText(/started by octocat/)).toBeInTheDocument();
  });

  it("says what a partial one missed", async () => {
    serve({ check: DEMO_CHECKS.partial, repos: ALL });
    mountAt(PAGE);
    expect(
      await screen.findByText(
        /parts missing: 217 visible .* 1 error\. 1 repository could not be read\./,
      ),
    ).toBeInTheDocument();
  });

  it("says why one failed", async () => {
    serve({ check: DEMO_CHECKS.failed, repos: ALL });
    mountAt(PAGE);
    expect(
      await screen.findByText(/The check failed\. GitHub refused/),
    ).toBeInTheDocument();
  });

  it("follows one to its end, announces it, and stops asking", async () => {
    let asked = 0;
    server.use(...adminHandlers({ takes: 50 }));
    server.events.on("request:start", ({ request }) => {
      if (
        request.method === "GET" &&
        request.url.endsWith("/api/v1/admin/repos")
      ) {
        asked += 1;
      }
    });
    const { user } = mountAt(PAGE);
    await rowOf("site");
    expect(screen.queryByText("acme/widgets")).not.toBeInTheDocument();

    const button = screen.getByRole("button", { name: "Check for missed" });
    await user.click(button);
    await screen.findByText("acme/widgets", undefined, { timeout: 5_000 });

    const said = screen
      .getAllByRole("status")
      .filter((el) => el.textContent.startsWith("The check finished: 217"));
    expect(said).toHaveLength(1);
    // The button was off for a while, and the focus never left it.
    expect(button).toHaveFocus();

    const settled = asked;
    await new Promise((resolve) => setTimeout(resolve, 2_500));
    expect(asked).toBe(settled);
    server.events.removeAllListeners();
  }, 15_000);
});

describe("acting on a repository", () => {
  it("ingests one, and moves the focus to the list it left", async () => {
    serve({ repos: [DEMO_ADMIN_REPOS.site, DEMO_ADMIN_REPOS.widgets] });
    server.use(
      http.post("*/api/v1/admin/repos/acme/widgets/ingest", () => {
        const queued = fresh({ ...DEMO_ADMIN_REPOS.widgets, state: "queued" });
        serve({ repos: [DEMO_ADMIN_REPOS.site, queued] });
        return HttpResponse.json(queued, { status: 202 });
      }),
    );
    const { user } = mountAt(PAGE);
    await user.click(
      await screen.findByRole("button", { name: "Ingest acme/widgets" }),
    );

    await screen.findByText("acme/widgets is queued.");
    await waitFor(() => {
      expect(screen.queryByText("acme/widgets")).not.toBeInTheDocument();
    });
    expect(screen.getByRole("region", { name: "Repositories" })).toHaveFocus();
  });

  it("keeps the focus on a row that stays", async () => {
    server.use(...adminHandlers({ takes: 50 }));
    const { user } = mountAt(`${PAGE}?show=all`);
    const button = await screen.findByRole("button", {
      name: "Re-ingest acme/docs",
    });
    await user.click(button);
    await screen.findByText("Waiting for a worker.");
    expect(button).toHaveAttribute("aria-disabled", "true");
    await waitFor(
      () => {
        expect(button).not.toHaveAttribute("aria-disabled", "true");
      },
      { timeout: 5_000 },
    );
    expect(button).toHaveFocus();
  }, 15_000);

  it("shows an ingest that was refused", async () => {
    serve({ repos: [DEMO_ADMIN_REPOS.widgets] });
    server.use(
      http.post("*/api/v1/admin/repos/acme/widgets/ingest", () =>
        HttpResponse.json({ error: "internal error" }, { status: 500 }),
      ),
    );
    const { user } = mountAt(PAGE);
    await user.click(
      await screen.findByRole("button", { name: "Ingest acme/widgets" }),
    );
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "acme/widgets could not be queued: internal error",
    );
  });

  it("asks before it ingests all that are ready", async () => {
    let posts = 0;
    serve({ repos: ALL });
    server.use(
      http.post("*/api/v1/admin/repos/ingest", () => {
        posts += 1;
        serve({
          repos: [fresh({ ...DEMO_ADMIN_REPOS.widgets, state: "queued" })],
        });
        return HttpResponse.json({ queued: 2 }, { status: 202 });
      }),
    );
    const { user } = mountAt(PAGE);
    const all = await screen.findByRole("button", {
      name: "Ingest all ready 2",
    });

    await user.click(all);
    const dialog = await screen.findByRole("dialog", {
      name: "Ingest 2 repositories?",
    });
    expect(dialog).toHaveTextContent(
      "1 private repository among them will be readable by everyone",
    );
    await user.keyboard("{Escape}");
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
    expect(posts).toBe(0);

    await user.click(all);
    await user.click(await screen.findByRole("button", { name: "Ingest all" }));
    expect(
      await screen.findByText("2 repositories are queued."),
    ).toBeInTheDocument();
    expect(posts).toBe(1);

    // Once nothing is on its way, the notice is no longer true.
    serve({ repos: [{ ...DEMO_ADMIN_REPOS.widgets, state: "ingested" }] });
    await waitFor(
      () => {
        expect(
          screen.queryByText("2 repositories are queued."),
        ).not.toBeInTheDocument();
      },
      { timeout: 5_000 },
    );
  });

  it("removes one, once its name and its documents were shown", async () => {
    server.use(...adminHandlers());
    const { user } = mountAt(PAGE);
    await user.click(
      await screen.findByRole("button", { name: "Remove acme/moved" }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Remove acme/moved?",
    });
    expect(dialog).toHaveTextContent("deletes 3 documents");
    await user.click(within(dialog).getByRole("button", { name: "Remove" }));

    expect(
      await screen.findByText("acme/moved was removed."),
    ).toBeInTheDocument();
    expect(screen.queryByText("acme/moved")).not.toBeInTheDocument();
  });

  it("reads the list again when a removal comes too late", async () => {
    serve({ repos: [DEMO_ADMIN_REPOS.moved] });
    server.use(
      http.delete("*/api/v1/admin/repos/acme/moved", () => {
        // The App can see it again: a check said so a moment ago.
        serve({
          repos: [
            {
              ...DEMO_ADMIN_REPOS.moved,
              state: "not_ingested",
              reason: "visible_again",
            },
          ],
        });
        return HttpResponse.json(
          { error: "the GitHub App can see it" },
          { status: 409 },
        );
      }),
    );
    const { user } = mountAt(PAGE);
    await user.click(
      await screen.findByRole("button", { name: "Remove acme/moved" }),
    );
    await user.click(await screen.findByRole("button", { name: "Remove" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "acme/moved was not removed: the GitHub App can see it",
    );
    expect(
      await screen.findByRole("button", { name: "Ingest acme/moved" }),
    ).toBeInTheDocument();
  });
});
