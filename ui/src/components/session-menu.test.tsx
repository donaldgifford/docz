import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";

import { routes } from "@/app/router";
import { server } from "@/test/server";

function mountAt(path: string) {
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

afterEach(() => {
  vi.useRealTimers();
});

/*
 * The menu is the design system's DropdownMenu, whose keyboard and
 * dismissal are its own tests'. These hold docz's part: which of the
 * session's states draws what, the identity shown, and that signing
 * out leaves nothing of the old session behind.
 */

describe("session menu", () => {
  it("shows the GitHub login and signs out through /login", async () => {
    let signedIn = true;
    server.use(
      http.get("*/api/v1/auth/session", () =>
        signedIn
          ? HttpResponse.json({
              provider: "github",
              subject: "1138",
              via: "cookie",
              scopes: ["public:read"],
              login: "donaldgifford",
            })
          : HttpResponse.json({ error: "session required" }, { status: 401 }),
      ),
      http.post("*/api/v1/auth/logout", () => {
        signedIn = false;
        return HttpResponse.json({ status: "signed out" });
      }),
    );
    const router = mountAt("/repos");
    const user = userEvent.setup();

    await user.click(
      await screen.findByRole("button", { name: "Account: donaldgifford" }),
    );
    // The trigger shows the provider too, so the query is the menu's own:
    // across the whole page it finds one or two by how far the menu has
    // mounted.
    const menu = await screen.findByRole("menu");
    expect(within(menu).getByText("via github")).toBeInTheDocument();

    await user.click(await screen.findByRole("menuitem", { name: "Sign out" }));

    expect(
      await screen.findByRole("link", { name: "Continue with GitHub" }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe("/login");
    // The cleared cache refetches the now-dead session — the avatar
    // disappears, proving nothing fetched under the old session
    // survived. No "Sign in" link appears: on /login the page itself
    // is the affordance.
    await waitFor(() => {
      expect(
        screen.queryByRole("button", { name: "Account: donaldgifford" }),
      ).not.toBeInTheDocument();
    });
    expect(screen.queryByTestId("session-sign-in")).not.toBeInTheDocument();
  });

  it("falls back to email for OIDC identities", async () => {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({
          provider: "okta",
          subject: "u-1138",
          via: "cookie",
          scopes: ["public:read"],
          email: "dev@example.com",
        }),
      ),
    );
    mountAt("/repos");

    expect(
      await screen.findByRole("button", { name: "Account: dev@example.com" }),
    ).toBeInTheDocument();
  });

  it("prefers an OIDC username to the email and the subject", async () => {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({
          provider: "keycloak",
          subject: "0b9f6c1e",
          via: "cookie",
          scopes: ["public:read"],
          name: "octocat",
          email: "dev@example.com",
        }),
      ),
    );
    mountAt("/repos");

    expect(
      await screen.findByRole("button", { name: "Account: octocat" }),
    ).toBeInTheDocument();
  });

  it("offers Sign in when there is no session", async () => {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({ error: "session required" }, { status: 401 }),
      ),
    );
    mountAt("/repos");

    expect(await screen.findByTestId("session-sign-in")).toHaveAttribute(
      "href",
      "/login",
    );
  });

  it("draws no frame, and so no Sign in, on /login itself", async () => {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({ error: "session required" }, { status: 401 }),
      ),
    );
    mountAt("/login");

    expect(
      await screen.findByRole("link", { name: "Continue with GitHub" }),
    ).toBeInTheDocument();
    // /login renders outside the frame (DESIGN-0028 §6): the page is
    // the sign-in affordance, with no sidebar to repeat it in.
    expect(
      screen.queryByRole("navigation", { name: "docz navigation" }),
    ).not.toBeInTheDocument();
    expect(screen.queryByTestId("session-sign-in")).not.toBeInTheDocument();
  });

  it("leaves the sidebar no foot at all in none-mode", async () => {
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
    mountAt("/repos");

    await screen.findByRole("navigation", { name: "docz navigation" });
    await waitFor(() => {
      expect(
        document.querySelector('[data-slot="sidebar-footer"]'),
      ).not.toBeInTheDocument();
    });
  });

  it("renders no auth chrome at all in none-mode", async () => {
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
    mountAt("/repos");

    // Wait for the probe to settle, then assert the anonymous branch
    // rendered nothing: no avatar, no Sign in, no Sign out anywhere.
    await waitFor(() => {
      expect(screen.queryByTestId("session-pending")).not.toBeInTheDocument();
    });
    expect(screen.queryByTestId("session-sign-in")).not.toBeInTheDocument();
    expect(screen.queryByTestId("session-unavailable")).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /^Account:/ }),
    ).not.toBeInTheDocument();
    expect(screen.queryByText("Sign out")).not.toBeInTheDocument();
  });

  it("shows the inert placeholder — not Sign in — on a 503", async () => {
    server.use(
      http.get("*/api/v1/auth/session", () =>
        HttpResponse.json({ error: "session unavailable" }, { status: 503 }),
      ),
    );
    mountAt("/repos");

    expect(await screen.findByTestId("session-unavailable")).toBeVisible();
    // The 503-never-logout invariant: the unknown state must not offer
    // the login link.
    expect(screen.queryByTestId("session-sign-in")).not.toBeInTheDocument();
  });

  it("recovers from a 503 to the avatar once the backend does", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let healthy = false;
    server.use(
      http.get("*/api/v1/auth/session", () =>
        healthy
          ? HttpResponse.json({
              provider: "github",
              subject: "1138",
              via: "cookie",
              scopes: ["public:read"],
              login: "donaldgifford",
            })
          : HttpResponse.json(
              { error: "session unavailable" },
              { status: 503 },
            ),
      ),
    );
    mountAt("/repos");

    expect(await screen.findByTestId("session-unavailable")).toBeVisible();

    // Backend comes back; the error-gated re-poll (30 s) picks it up
    // without a reload or remount.
    healthy = true;
    await act(async () => {
      await vi.advanceTimersByTimeAsync(31_000);
    });
    expect(
      await screen.findByRole("button", { name: "Account: donaldgifford" }),
    ).toBeInTheDocument();
  });
});
