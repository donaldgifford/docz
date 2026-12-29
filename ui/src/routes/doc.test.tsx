import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { routes } from "@/app/router";
import { railEntries } from "@/layout/place";
import { DEMO_DOCS, DEMO_LAYOUTS } from "@/mocks/fixtures";
import { failDocLayouts, server } from "@/test/server";

const DOC_URL = "/donaldgifford/docz-site/design/DESIGN-0001";
const DOC_ENDPOINT = "*/api/v1/repos/:owner/:name/types/:type/docs/:docId";

function mountAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

async function findRenderedDesign0001() {
  return await screen.findByRole(
    "heading",
    { level: 1, name: "docz-site: cross-repo docz reader and search UI" },
    { timeout: 10_000 },
  );
}

describe("reader four-state matrix", () => {
  it("shows the skeleton while loading, then the document", async () => {
    mountAt(DOC_URL);

    await waitFor(() => {
      expect(screen.getByTestId("doc-skeleton")).toBeInTheDocument();
    });

    await findRenderedDesign0001();
    expect(screen.queryByTestId("doc-skeleton")).not.toBeInTheDocument();
    // id line derived from doc_id
    expect(screen.getByText("DESIGN / 0001")).toBeInTheDocument();
    // breadcrumb current segment is the file name from `path`
    expect(
      screen.getByText(
        "0001-docz-site-cross-repo-docz-reader-and-search-ui.md",
      ),
    ).toBeInTheDocument();
  });

  it("renders the neutral panel on 404", async () => {
    mountAt("/donaldgifford/docz-site/design/DESIGN-9999");
    expect(
      await screen.findByText("Not found — or not visible to you"),
    ).toBeInTheDocument();
  });

  it("redirects to /login on 401 and stashes the destination", async () => {
    server.use(
      http.get(DOC_ENDPOINT, () =>
        HttpResponse.json({ error: "session required" }, { status: 401 }),
      ),
    );
    mountAt(DOC_URL);

    expect(
      await screen.findByRole("link", { name: "Continue with GitHub" }),
    ).toHaveAttribute("href", "/auth/login?provider=github");
    expect(sessionStorage.getItem("docz:auth:return-to")).toBe(DOC_URL);
  });

  it("renders an inline error with a working retry", async () => {
    let calls = 0;
    server.use(
      http.get(DOC_ENDPOINT, () => {
        calls += 1;
        if (calls === 1) {
          return HttpResponse.json(
            { error: "meilisearch is on fire" },
            { status: 500 },
          );
        }
        return undefined; // fall through to the fixture handler
      }),
    );
    mountAt(DOC_URL);

    expect(
      await screen.findByText("meilisearch is on fire"),
    ).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    await findRenderedDesign0001();
  });

  it("treats a 503 as a retryable outage, never a logout", async () => {
    // The session gate's 503 (SessionUnavailableError) means the
    // backend is unreachable — state unknown. The route must show the
    // inline error panel and must NOT stash-and-redirect to /login.
    let calls = 0;
    server.use(
      http.get(DOC_ENDPOINT, () => {
        calls += 1;
        if (calls === 1) {
          return HttpResponse.json(
            { error: "session unavailable" },
            { status: 503 },
          );
        }
        return undefined; // fall through to the fixture handler
      }),
    );
    mountAt(DOC_URL);

    expect(await screen.findByText("session unavailable")).toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: "Continue with GitHub" }),
    ).not.toBeInTheDocument();
    expect(sessionStorage.getItem("docz:auth:return-to")).toBeNull();

    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    await findRenderedDesign0001();
  });
});

describe("the document's header", () => {
  it("shows the model's title, summary, and status once", async () => {
    mountAt(DOC_URL);
    const title = await findRenderedDesign0001();
    const header = title.closest("header");
    if (header === null) {
      throw new Error("the title is not in a header");
    }
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
    expect(within(header).getByText("DESIGN / 0001")).toBeInTheDocument();
    expect(within(header).getByText("Implemented")).toBeInTheDocument();
    expect(within(header).getByText("Donald Gifford")).toBeInTheDocument();
    expect(within(header).getByText("created 2026-07-09")).toBeInTheDocument();

    // The lead paragraph is the header's summary and leaves the body.
    const summary = within(header).getByTestId("doc-summary");
    const lead = summary.querySelector("p");
    expect(lead).toHaveAttribute("data-line", "12");
    const view = screen.getByTestId("document-view");
    expect(view.querySelector('[data-line="12"]')).toBeNull();
    expect(view).not.toHaveTextContent(lead?.textContent ?? "missing");
  });

  it("has no summary for a document whose model names none", async () => {
    mountAt("/donaldgifford/docz-site/runbook/RUNBOOK-0001");
    await screen.findByTestId("document-view", undefined, { timeout: 10_000 });
    expect(screen.queryByTestId("doc-summary")).not.toBeInTheDocument();
  });

  it("is the document's own, with no summary, without a model", async () => {
    failDocLayouts();
    mountAt(DOC_URL);
    const title = await findRenderedDesign0001();
    const header = title.closest("header");
    if (header === null) {
      throw new Error("the title is not in a header");
    }
    expect(within(header).getByText("Implemented")).toBeInTheDocument();
    expect(within(header).getByText("created 2026-07-09")).toBeInTheDocument();
    expect(screen.queryByTestId("doc-summary")).not.toBeInTheDocument();
    // The lead paragraph stays in the body.
    expect(document.querySelector("article.doc-prose > p")).not.toBeNull();
  });
});

async function openDetails() {
  const trigger = await screen.findByRole("button", {
    name: /^Details\s*donaldgifford\/docz-site$/,
  });
  expect(trigger).toHaveAttribute("aria-expanded", "false");
  await userEvent.click(trigger);
  return trigger;
}

describe("the details disclosure", () => {
  it("falls back in the header when the document's fields are empty", async () => {
    // Without a model the header's values are the document's own.
    failDocLayouts();
    const base = DEMO_DOCS.find((doc) => doc.doc_id === "DESIGN-0001");
    server.use(
      http.get(DOC_ENDPOINT, () =>
        HttpResponse.json({
          ...base,
          status: "",
          author: "",
          created: "",
        }),
      ),
    );
    mountAt(DOC_URL);
    const title = await findRenderedDesign0001();

    // header meta: no pill, author falls back, no created date
    expect(screen.getByText("unassigned")).toBeInTheDocument();
    expect(title.closest("header")).not.toHaveTextContent("created");
  });

  it("is closed, and holds the repository, the source, and the views", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();

    // Closed: nothing of it is on the page but the repository's name.
    expect(
      screen.queryByRole("tablist", { name: "Document format" }),
    ).toBeNull();
    expect(screen.queryByRole("link", { name: "json" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Metadata" })).toBeNull();

    await openDetails();
    expect(screen.getAllByRole("term").map((term) => term.textContent)).toEqual(
      ["Type", "Repo", "Source", "View"],
    );
    expect(screen.getByText("design · DESIGN-0001")).toBeInTheDocument();
    const repoRow = screen.getByText("Repo", { selector: "dt" }).parentElement;
    expect(
      within(repoRow ?? document.body).getByRole("link", {
        name: "donaldgifford/docz-site",
      }),
    ).toHaveAttribute("href", "/donaldgifford/docz-site");
    expect(
      screen.getByText(
        "docs/design/0001-docz-site-cross-repo-docz-reader-and-search-ui.md",
        { selector: "dd *" },
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "json" })).toHaveAttribute(
      "href",
      "/api/v1/repos/donaldgifford/docz-site/types/design/docs/DESIGN-0001",
    );
    // git_sha is the blob SHA, a cache key rather than a commit, so the
    // reader shows no detail for it (#169).
    expect(screen.queryByText("Commit")).not.toBeInTheDocument();
    expect(
      screen.queryByText("fixture-sha-design-0001".slice(0, 7)),
    ).not.toBeInTheDocument();
  });

  it("switches between the document and its markdown", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();
    await openDetails();

    const formats = screen.getByRole("tablist", { name: "Document format" });
    expect(within(formats).getByRole("tab", { name: "html" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await userEvent.click(within(formats).getByRole("tab", { name: "md" }));
    expect(
      screen.getByRole("region", { name: "raw markdown" }),
    ).toBeInTheDocument();
    expect(screen.queryByTestId("document-view")).not.toBeInTheDocument();
  });

  it("sits beside Lifecycle, both closed", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();
    const lifecycle = await screen.findByRole("button", {
      name: /^Lifecycle\s*Implemented$/,
    });
    const details = screen.getByRole("button", { name: /^Details/ });
    expect(lifecycle).toHaveAttribute("aria-expanded", "false");
    expect(details).toHaveAttribute("aria-expanded", "false");
    expect(lifecycle.closest(".grid")).toBe(details.closest(".grid"));
  });
});

describe("View in Confluence", () => {
  it("links the document's Confluence page in a new tab", async () => {
    const base = DEMO_DOCS.find((doc) => doc.doc_id === "DESIGN-0001");
    const url = "https://example.atlassian.net/wiki/spaces/DOCZ/pages/65861";
    server.use(
      http.get(DOC_ENDPOINT, () =>
        HttpResponse.json({ ...base, confluence_url: url }),
      ),
    );
    mountAt(DOC_URL);
    await findRenderedDesign0001();

    const link = screen.getByRole("link", { name: "View in Confluence" });
    expect(link).toHaveAttribute("href", url);
    expect(link).toHaveAttribute("target", "_blank");
    expect(link).toHaveAttribute("rel", "noopener noreferrer");
  });

  it("shows no link for a document with no page", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();

    expect(
      screen.queryByRole("link", { name: "View in Confluence" }),
    ).not.toBeInTheDocument();
  });
});

describe("lifecycle disclosure", () => {
  // The docz-api design doc is ~1200 lines; give the pipeline headroom.
  it(
    "stays closed by default and marks stops around the doc status",
    { timeout: 20_000 },
    async () => {
      // docz-api DESIGN-0001 is Approved: Draft, In Review done; Approved
      // current; Implemented, Abandoned pending.
      mountAt("/donaldgifford/docz-api/design/DESIGN-0001");
      await screen.findByRole(
        "heading",
        { level: 1, name: /docz-api cross-repo docz registry/ },
        { timeout: 10_000 },
      );

      // Closed, it says the status in force; the steps come with opening.
      const trigger = await screen.findByRole("button", {
        name: /^Lifecycle\s*Approved$/,
      });
      expect(trigger).toHaveAttribute("aria-expanded", "false");
      await userEvent.click(trigger);
      const steps = document.querySelector('[data-slot="stepper"]');
      expect(
        [...(steps?.querySelectorAll("li") ?? [])].map((step) => [
          step.textContent,
          step.dataset.status,
        ]),
      ).toEqual([
        ["Draft", "done"],
        ["In Review", "done"],
        ["Approved", "current"],
        ["Implemented", "upcoming"],
        ["Abandoned", "upcoming"],
      ]);
    },
  );
});

describe("xref linking in the reader", () => {
  it("links sibling doc ids mentioned in the body", async () => {
    const base = DEMO_DOCS.find((doc) => doc.doc_id === "DESIGN-0001");
    server.use(
      http.get(DOC_ENDPOINT, () =>
        HttpResponse.json({
          ...base,
          raw_md: "# T\n\nSee IMPL-0001 for the build plan.",
          content_hash: "xref-test-hash",
        }),
      ),
    );
    mountAt(DOC_URL);

    const xref = await screen.findByRole(
      "link",
      { name: "IMPL-0001" },
      { timeout: 10_000 },
    );
    expect(xref).toHaveAttribute(
      "href",
      "/donaldgifford/docz-site/impl/IMPL-0001",
    );
    expect(xref).toHaveAttribute("data-xref");
  });
});

describe("portal sibling navigation", () => {
  it("swaps documents through the repo nav without a reload", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();

    // The sidebar holds the repository's documents; other types' rows
    // start closed, so open impl first.
    await userEvent.click(
      await screen.findByRole("button", { name: "impl, show contents" }),
    );
    await userEvent.click(
      await screen.findByRole("link", { name: /IMPL-0001 · docz-site MVP/ }),
    );

    expect(
      await screen.findByRole(
        "heading",
        { level: 1, name: /docz-site MVP: phased build/ },
        { timeout: 10_000 },
      ),
    ).toBeInTheDocument();
    // The sidebar follows: the document it opened is the current page.
    expect(
      screen.getByRole("link", { name: /IMPL-0001 · docz-site MVP/ }),
    ).toHaveAttribute("aria-current", "page");
  });
});

describe("relative link resolution in the reader", () => {
  it("resolves the RFC-0001 References footer end-to-end", async () => {
    mountAt("/donaldgifford/docz-api/rfc/RFC-0001");
    await screen.findByRole(
      "heading",
      { level: 1, name: /Relative doc links resolve/ },
      { timeout: 10_000 },
    );

    // ../design/….md#goals → the sibling design doc's canonical route,
    // fragment kept, upgraded to a router link (linkified pass lands
    // once the repo doc index resolves).
    const resolved = await screen.findByRole(
      "link",
      { name: "docz-api registry design" },
      { timeout: 10_000 },
    );
    await waitFor(() => {
      expect(resolved).toHaveAttribute(
        "href",
        "/donaldgifford/docz-api/design/DESIGN-0001#goals",
      );
    });
    expect(resolved).toHaveAttribute("data-xref");
    expect(
      screen.getByRole("link", { name: "OpenAPI contract design" }),
    ).toHaveAttribute("href", "/donaldgifford/docz-api/design/DESIGN-0002");

    // A file docz never ingested and an absolute URL stay as written.
    expect(
      screen.getByRole("link", { name: "an ADR docz-api never ingested" }),
    ).toHaveAttribute("href", "../adr/0001-not-ingested.md");
    expect(
      screen.getByRole("link", { name: "the vendored spec on GitHub" }),
    ).toHaveAttribute(
      "href",
      "https://github.com/donaldgifford/docz/blob/main/api/openapi.yaml",
    );
  });
});

describe("filename URL fallback", () => {
  function mountRouterAt(path: string) {
    const router = createMemoryRouter(routes, { initialEntries: [path] });
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    return router;
  }

  it("redirects a unique .md basename to the canonical route, hash kept", async () => {
    const router = mountRouterAt(
      "/donaldgifford/docz-site/design/0001-docz-site-cross-repo-docz-reader-and-search-ui.md#decision-log",
    );

    await findRenderedDesign0001();
    expect(router.state.location.pathname).toBe(
      "/donaldgifford/docz-site/design/DESIGN-0001",
    );
    expect(router.state.location.hash).toBe("#decision-log");
  });

  it("keeps the not-found panel when no basename matches", async () => {
    mountRouterAt("/donaldgifford/docz-site/design/9999-nope.md");
    expect(
      await screen.findByText("Not found — or not visible to you"),
    ).toBeInTheDocument();
  });

  it("keeps the not-found panel when the basename is ambiguous", async () => {
    // Every type serves a doc whose path ends in the same filename, so
    // the shared-basename URL identifies more than one doc.
    const base = DEMO_DOCS.find((doc) => doc.doc_id === "DESIGN-0001");
    server.use(
      http.get("*/api/v1/repos/:owner/:name/types/:type/docs", ({ params }) =>
        HttpResponse.json({
          docs: [
            {
              ...base,
              doc_id: `${String(params.type).toUpperCase()}-0001`,
              path: `docs/${String(params.type)}/0001-shared.md`,
            },
          ],
        }),
      ),
    );
    mountRouterAt("/donaldgifford/docz-site/design/0001-shared.md");

    expect(
      await screen.findByText("Not found — or not visible to you"),
    ).toBeInTheDocument();
  });
});

describe("without a layout model", () => {
  const LAYOUT_ENDPOINT =
    "*/api/v1/repos/:owner/:name/types/:type/docs/:docId/layout";

  async function expectFlat() {
    await findRenderedDesign0001();
    // The whole document as one piece of markdown, no sections.
    expect(screen.queryByTestId("document-view")).not.toBeInTheDocument();
    expect(document.querySelector("section[data-section]")).toBeNull();
    const article = document.querySelector("article.doc-prose");
    expect(article?.querySelector("h2")).toHaveTextContent("Overview");

    // Its rail is the render's own headings, each with a target.
    const rail = screen.getAllByRole("navigation", { name: "On this page" })[0];
    if (rail === undefined) {
      throw new Error("no rail");
    }
    const links = within(rail).getAllByRole("link");
    expect(links.length).toBeGreaterThan(5);
    for (const link of links) {
      const id = link.getAttribute("href")?.slice(1) ?? "";
      expect(document.getElementById(id), `#${id}`).not.toBeNull();
    }

    // Nothing tells the reader: no error panel, no note.
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(screen.queryByTestId("doc-fallback-note")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /retry/i })).toBeNull();
  }

  it("draws the flat render with its rail when the layout fails", async () => {
    failDocLayouts();
    mountAt(DOC_URL);
    await expectFlat();
  });

  it("draws it when the layout answers 404 for a document that exists", async () => {
    // A docz-api older than the route.
    server.use(
      http.get(LAYOUT_ENDPOINT, () =>
        HttpResponse.json({ error: "not found" }, { status: 404 }),
      ),
    );
    mountAt(DOC_URL);
    await expectFlat();
  });

  it("draws it when the layout answers something that is not a model", async () => {
    server.use(http.get(LAYOUT_ENDPOINT, () => HttpResponse.error()));
    mountAt(DOC_URL);
    await expectFlat();
  });

  it("asks for the layout once and does not retry it", async () => {
    let asked = 0;
    server.use(
      http.get(LAYOUT_ENDPOINT, () => {
        asked += 1;
        return HttpResponse.json({ error: "boom" }, { status: 500 });
      }),
    );
    mountAt(DOC_URL);
    await findRenderedDesign0001();
    expect(asked).toBe(1);
  });
});

describe("an old ?tab= link", () => {
  function mountRouter(path: string) {
    const router = createMemoryRouter(routes, { initialEntries: [path] });
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    return router;
  }

  it("redirects, with replace, to the hash of the tab's section", async () => {
    const scrolled = vi.spyOn(Element.prototype, "scrollIntoView");
    const router = mountRouter(
      "/donaldgifford/docz-site/impl/IMPL-0001?tab=phases",
    );
    await screen.findByTestId("document-view", undefined, { timeout: 10_000 });

    expect(router.state.location.search).toBe("");
    expect(router.state.location.hash).toBe("#implementation-phases");
    // Replaced: the old link is not left in the history to bounce off.
    expect(router.state.historyAction).toBe("REPLACE");
    // And the reader is taken there.
    const target = document.getElementById("implementation-phases");
    expect(target?.tagName).toBe("H2");
    expect(scrolled.mock.instances).toContain(target);
    scrolled.mockRestore();
  });

  it("keeps the rest of the query and drops a tab no section has", async () => {
    const router = mountRouter(`${DOC_URL}?tab=no-such-tab&x=1#overview`);
    await findRenderedDesign0001();
    expect(router.state.location.search).toBe("?x=1");
    expect(router.state.location.hash).toBe("#overview");
  });

  it("drops the tab when there is no model to place it in", async () => {
    failDocLayouts();
    const router = mountRouter(`${DOC_URL}?tab=testing`);
    await findRenderedDesign0001();
    expect(router.state.location.search).toBe("");
    expect(router.state.location.hash).toBe("");
  });
});

describe("a link to a heading", () => {
  it("lands on it once the document is drawn", async () => {
    const scrolled = vi.spyOn(Element.prototype, "scrollIntoView");
    mountAt(`${DOC_URL}#testing-strategy`);
    await findRenderedDesign0001();
    await waitFor(() => {
      expect(scrolled.mock.instances).toContain(
        document.getElementById("testing-strategy"),
      );
    });
    scrolled.mockRestore();
  });

  it("does nothing for a hash the document has no element for", async () => {
    const scrolled = vi.spyOn(Element.prototype, "scrollIntoView");
    mountAt(`${DOC_URL}#%E0%A4%A`);
    await findRenderedDesign0001();
    expect(scrolled).not.toHaveBeenCalled();
    scrolled.mockRestore();
  });
});

describe("the rail", () => {
  it.each([
    ["design", "donaldgifford/docz-site", "DESIGN-0001"],
    ["impl", "donaldgifford/docz-site", "IMPL-0001"],
    ["runbook", "donaldgifford/docz-site", "RUNBOOK-0001"],
    ["rfc", "donaldgifford/docz-api", "RFC-0001"],
  ])(
    "lists a %s's sections and their headings, each with its target",
    { timeout: 20_000 },
    async (type, repo, docId) => {
      const layout = DEMO_LAYOUTS[`${repo}/${docId}`];
      if (layout === undefined) {
        throw new Error("no demo layout");
      }
      mountAt(`/${repo}/${type}/${docId}`);
      await screen.findByTestId("document-view", undefined, {
        timeout: 10_000,
      });

      const rail = screen.getAllByRole("navigation", {
        name: "On this page",
      })[0];
      if (rail === undefined) {
        throw new Error("no rail");
      }
      const want = railEntries(layout);
      const links = within(rail).getAllByRole("link");
      expect(links.map((link) => link.getAttribute("href"))).toEqual(
        want.map((entry) => `#${entry.id}`),
      );
      expect(links.map((link) => link.textContent)).toEqual(
        want.map((entry) => entry.text),
      );
      for (const entry of want) {
        expect(
          document.querySelectorAll(`[id="${entry.id}"]`),
          `#${entry.id}`,
        ).toHaveLength(1);
      }
    },
  );
});

describe("the narrow rail", () => {
  it("is a closed disclosure above the article, built from the model", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();
    const sections = [
      ...document.querySelectorAll("section[data-section]"),
    ].map((el) => el.getAttribute("data-section"));

    const trigger = screen.getByRole("button", {
      name: new RegExp(`^On this page\\s*${String(sections.length)} sections$`),
    });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    // Shown only below the frame's 1181px breakpoint, where the rail hides.
    expect(trigger.closest('[class*="min-[1181px]:hidden"]')).not.toBeNull();
    expect(
      trigger.compareDocumentPosition(screen.getByTestId("document-view")) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();

    await userEvent.click(trigger);
    const list = screen.getByRole("navigation", { name: "Sections" });
    const hrefs = within(list)
      .getAllByRole("link")
      .map((link) => link.getAttribute("href"));
    for (const id of sections) {
      expect(hrefs).toContain(`#${id ?? ""}`);
    }
  });
});

describe("ToC anchor navigation", () => {
  it("links every collected heading to a real anchor in the article", async () => {
    mountAt(DOC_URL);
    await findRenderedDesign0001();

    const tocLists = screen.getAllByText("On this page");
    expect(tocLists.length).toBeGreaterThan(0);

    const anchors = document.querySelectorAll('a[href^="#"]');
    expect(anchors.length).toBeGreaterThan(5);
    for (const anchor of anchors) {
      const id = anchor.getAttribute("href")?.slice(1) ?? "";
      expect(
        document.getElementById(id),
        `#${id} has no target`,
      ).not.toBeNull();
    }
  });
});
