import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
/// <reference types="node" />
import { readFileSync, statSync } from "node:fs";

import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { createMemoryRouter, MemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { routes } from "@/app/router";
import { SECTION_DRAWERS } from "@/layout/components/drawers";
import { DEMO_ADMIN_REPOS, DEMO_CHECKS } from "@/mocks/admin";
import { createReviewClient } from "@/review/api";
import { ReviewApp } from "@/review/app";
import { FakeReviewServer } from "@/review/fake-server";
import { reviewDocument, TOKEN } from "@/review/testing";
import { expectNoAxeViolations } from "@/test/axe";
import { corpus, mountCorpus } from "@/test/layout-corpus";
import { server } from "@/test/server";
import { BOOM_PATH, routesWithThrow } from "@/test/throwing-routes";

import type { DocumentLayout } from "@/api/__generated__/docz-api.schemas";

// mermaid can't render in jsdom (no SVG measurement); the rejecting
// mock pins the specimen page's diagrams to MermaidBlock's source
// fallback, which is the markup this sweep covers. The real render is
// swept in e2e/a11y.spec.ts.
//
// `default.initialize` and `default.render` are the ENTIRE surface
// MermaidBlock touches, in v12 as in v11 — `mermaidInitConfig()` builds
// the config without a mermaid instance, so nothing here needs to grow
// when that config does. Add a member only when the module starts using
// one, or this mock quietly diverges from what it stands in for.
vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(() => Promise.reject(new Error("jsdom"))),
  },
}));

/*
 * Phase 4 accessibility sweep: every core view mounts against the MSW
 * fixtures, waits for real content, and must produce zero
 * serious/critical axe violations (color-contrast excluded — jsdom
 * can't compute it; see src/test/axe.ts for where contrast IS checked).
 */

const AXE_TIMEOUT = 20_000;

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

describe("axe: core views", () => {
  it(
    "directory with mixed doc/page hits",
    { timeout: AXE_TIMEOUT },
    async () => {
      mountAt("/");
      await screen.findByTestId("results-count", undefined, {
        timeout: 10_000,
      });
      // The fixture org publishes pages — wait for a page row so the
      // sweep covers the mixed-source list (IMPL-0005 Phase 3).
      await screen.findByRole(
        "link",
        { name: /Local development against a real docz-api/ },
        { timeout: 10_000 },
      );
      await expectNoAxeViolations();
    },
  );

  it("repos index", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/repos");
    await screen.findByRole(
      "heading",
      { name: "Repositories" },
      { timeout: 10_000 },
    );
    await screen.findByText("donaldgifford/docz-site");
    await expectNoAxeViolations();
  });

  it("ingest status, every state", { timeout: AXE_TIMEOUT }, async () => {
    server.use(
      http.get("*/api/v1/admin/repos", () =>
        HttpResponse.json({
          check: DEMO_CHECKS.partial,
          repos: Object.values(DEMO_ADMIN_REPOS),
        }),
      ),
    );
    mountAt("/admin/repos?show=all");
    await userEvent.click(
      await screen.findByText(/1 warning$/, undefined, { timeout: 10_000 }),
    );
    await expectNoAxeViolations();

    await userEvent.click(
      screen.getByRole("button", { name: "Remove acme/moved" }),
    );
    await screen.findByRole("dialog", { name: "Remove acme/moved?" });
    await expectNoAxeViolations();
  });

  it("sidebar with nav pins", { timeout: AXE_TIMEOUT }, async () => {
    window.__DOCZ_CONFIG__ = {
      nav: [{ label: "RFCs", href: "/donaldgifford/docz-api/rfc" }],
    };
    try {
      mountAt("/repos");
      await screen.findByRole("link", { name: "RFCs" }, { timeout: 10_000 });
      await expectNoAxeViolations();
    } finally {
      delete window.__DOCZ_CONFIG__;
    }
  });

  it("repo home with an index.md", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/donaldgifford/docz-api");
    await screen.findByRole(
      "heading",
      { level: 1, name: /docz-api/ },
      { timeout: 10_000 },
    );
    await expectNoAxeViolations();
  });

  it("repo home, generated fallback", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/donaldgifford/docz-site");
    await screen.findByText(/No/, { exact: false }, { timeout: 10_000 });
    await screen.findByText("configured in docz.yaml.", { exact: false });
    await expectNoAxeViolations();
  });

  it("repo changelog", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/donaldgifford/docz-site/changelog");
    await screen.findByRole(
      "heading",
      { level: 1, name: "Changelog" },
      { timeout: 10_000 },
    );
    await expectNoAxeViolations();
  });

  it("page reader with the pages tree", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/donaldgifford/docz-site/pages/guides/local-dev.md");
    await screen.findByRole(
      "heading",
      { level: 1, name: "Local development against a real docz-api" },
      { timeout: 10_000 },
    );
    // The sidebar's pages tree, active branch auto-expanded — wait for a
    // tree link so the sweep covers it (IMPL-0005 Phase 3).
    await screen.findAllByRole(
      "link",
      { name: "Design Documents" },
      { timeout: 10_000 },
    );
    await expectNoAxeViolations();
  });

  it("markdown specimen page", { timeout: AXE_TIMEOUT }, async () => {
    // docs/guides/markdown-specimen.md: every construct the pipeline
    // renders, on one page — headings, alerts, code chrome, tables,
    // footnotes, raw HTML, task lists — so a regression in any of them
    // trips the sweep here rather than on a real document.
    const { container } = mountAt(
      "/donaldgifford/docz-site/pages/guides/markdown-specimen.md",
    );
    await screen.findByRole(
      "heading",
      { level: 1, name: "Markdown rendering specimen" },
      { timeout: 10_000 },
    );
    // Every mermaid fence must settle on the fallback before the sweep.
    await waitFor(() => {
      expect(
        container.querySelectorAll('[data-mermaid-fallback="failed"]'),
      ).toHaveLength(3);
    });
    // The three widgets drawn and the invalid one explained (IMPL-0030),
    // so the sweep sees a valid and an invalid block.
    await waitFor(
      () => {
        expect(container.querySelectorAll("figure.widget")).toHaveLength(3);
        expect(container.querySelectorAll(".widget-invalid")).toHaveLength(1);
      },
      { timeout: 10_000 },
    );
    await expectNoAxeViolations();
  });

  it("type listing page", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/donaldgifford/docz-site/design");
    await screen.findByRole("table", undefined, { timeout: 10_000 });
    await expectNoAxeViolations();
  });

  it("doc reader", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/donaldgifford/docz-site/design/DESIGN-0001");
    await screen.findByRole(
      "heading",
      { level: 1, name: /docz-site/ },
      { timeout: 10_000 },
    );
    await expectNoAxeViolations();
  });

  it("login page", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/login");
    await screen.findByRole(
      "link",
      { name: "Continue with GitHub" },
      { timeout: 10_000 },
    );
    await expectNoAxeViolations();
  });

  it("login page, none-mode panel", { timeout: AXE_TIMEOUT }, async () => {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({
          provider: "none",
          subject: "anonymous",
          via: "anonymous",
          scopes: [],
          login: "anonymous",
        }),
      ),
    );
    mountAt("/login");
    await screen.findByTestId("login-auth-disabled", undefined, {
      timeout: 10_000,
    });
    await expectNoAxeViolations();
  });

  it("session menu open", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/repos");
    await userEvent.click(
      await screen.findByRole(
        "button",
        { name: "Account: donaldgifford" },
        { timeout: 10_000 },
      ),
    );
    await screen.findByRole("menuitem", { name: "Sign out" });
    await expectNoAxeViolations();
  });

  it("command palette open", { timeout: AXE_TIMEOUT }, async () => {
    mountAt("/");
    await screen.findByTestId("results-count", undefined, { timeout: 10_000 });
    await userEvent.keyboard("/");
    const dialog = await screen.findByRole(
      "dialog",
      { name: "Search documents" },
      { timeout: 10_000 },
    );
    // Swept with its hits in it: the rows, the filters, and the preview.
    await within(dialog).findByText(/docz-site — \d+ matches/);
    await expectNoAxeViolations();
  });

  // The error boundary is the one UI surface DESIGN-0006 adds, so it
  // owes the same sweep as every other view: a panel with no heading or
  // an unfocusable recovery link would fail here (Component 9).
  it("route error boundary", { timeout: AXE_TIMEOUT }, async () => {
    const consoleError = vi
      .spyOn(console, "error")
      .mockImplementation(() => undefined);
    try {
      const router = createMemoryRouter(routesWithThrow(), {
        initialEntries: [BOOM_PATH],
      });
      const queryClient = new QueryClient({
        defaultOptions: { queries: { retry: false } },
      });
      render(
        <QueryClientProvider client={queryClient}>
          <RouterProvider router={router} />
        </QueryClientProvider>,
      );
      await screen.findByText("Something went wrong");
      await expectNoAxeViolations();
    } finally {
      consoleError.mockRestore();
    }
  });

  // docz-review's page (DESIGN-0024): its own entry, so its own sweep.
  it("review page", { timeout: AXE_TIMEOUT }, async () => {
    const fake = new FakeReviewServer({
      token: TOKEN,
      documents: [reviewDocument()],
    });
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <ReviewApp client={createReviewClient(TOKEN, fake.fetch)} />
        </MemoryRouter>
      </QueryClientProvider>,
    );
    await screen.findByText("Postgres");
    await expectNoAxeViolations();
  });
});

/*
 * The document view's components (IMPL-0036 Phase 7). For each component
 * the smallest corpus document that has it is drawn as the reader draws
 * it and swept in each state it has: as it opens (resolved questions and
 * scenarios closed), with every disclosure open, and with each task
 * filter on.
 */

/** The smallest corpus document per component, each document once. */
function documentsByComponent(): [components: string, name: string][] {
  const docs = corpus()
    .map((doc) => ({
      name: doc.name,
      size: statSync(doc.markdown).size,
      components: new Set<string>(
        (
          JSON.parse(readFileSync(doc.layout, "utf8")) as DocumentLayout
        ).sections.map((section) => section.component),
      ),
    }))
    .sort((a, b) => a.size - b.size);
  const picked = new Map<string, string[]>();
  for (const component of Object.keys(SECTION_DRAWERS).sort()) {
    const doc = docs.find((candidate) => candidate.components.has(component));
    if (doc === undefined) {
      throw new Error(`no corpus document has a ${component} section`);
    }
    picked.set(doc.name, [...(picked.get(doc.name) ?? []), component]);
  }
  return [...picked].map(([name, components]) => [components.join(", "), name]);
}

describe("axe: the document view's components", () => {
  const cases = documentsByComponent();

  it("covers every component", () => {
    expect(
      cases.flatMap(([components]) => components.split(", ")).sort(),
    ).toEqual(Object.keys(SECTION_DRAWERS).sort());
  });

  it.each(cases)("%s (%s)", { timeout: 3 * AXE_TIMEOUT }, async (drawn) => {
    const name = cases.find(([components]) => components === drawn)?.[1] ?? "";
    const { container } = await mountCorpus(name);
    for (const component of drawn.split(", ")) {
      expect(
        container.querySelector(`section[data-component="${component}"]`),
        component,
      ).not.toBeNull();
    }
    await expectNoAxeViolations(container);

    const closed = container.querySelectorAll(
      '[data-slot="disclosure"] button[aria-expanded="false"]',
    );
    for (const trigger of closed) {
      fireEvent.click(trigger);
    }
    if (closed.length > 0) {
      await expectNoAxeViolations(container);
    }

    const filterBars = screen.queryAllByRole("tablist", {
      name: "Tasks shown",
    });
    if (drawn.split(", ").includes("phases")) {
      expect(filterBars.length).toBeGreaterThan(0);
    }
    for (const filters of filterBars) {
      for (const label of ["Open", "Done"]) {
        fireEvent.click(within(filters).getByRole("tab", { name: label }));
        await expectNoAxeViolations(container);
      }
    }
  });
});
