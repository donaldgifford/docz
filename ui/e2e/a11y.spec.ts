import { expect, test } from "@playwright/test";

import { arrived, SHELL_MODES, useShellMode } from "./appearances";
import { expectNoBlockingViolations, watchFragmentRequests } from "./checks";

/*
 * Full-rule axe in a real browser — including color-contrast, which
 * the jsdom sweep (src/a11y/axe.test.tsx) cannot compute. Same bar:
 * zero serious/critical violations. Every view runs under every theme
 * and, on a theme with modes, both of them (IMPL-0030 Phase 3).
 */

for (const appearance of SHELL_MODES) {
  test.describe(appearance.label, () => {
    test("directory passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      await page.goto("/");
      await expect(
        page.getByText("docz-site: cross-repo docz reader and search UI"),
      ).toBeVisible();
      await expectNoBlockingViolations(page);
    });

    test("reader passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      await page.goto("/donaldgifford/docz-site/design/DESIGN-0001");
      await expect(
        page.getByRole("heading", {
          level: 1,
          name: "docz-site: cross-repo docz reader and search UI",
        }),
      ).toBeVisible();
      await expectNoBlockingViolations(page);
    });

    test("each demo document's view passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      const fragments = watchFragmentRequests(page);
      for (const [path, component] of [
        ["/donaldgifford/docz-site/impl/IMPL-0001", "phases"],
        ["/donaldgifford/docz-site/runbook/RUNBOOK-0001", "procedures"],
        ["/donaldgifford/docz-api/design/DESIGN-0001", "questions"],
        ["/donaldgifford/docz-api/design/DESIGN-0002", "cards"],
        ["/donaldgifford/docz-api/rfc/RFC-0001", "text"],
      ] as const) {
        await page.goto(path);
        await expect(
          page
            .getByTestId("document-view")
            .locator(`section[data-component="${component}"]`)
            .first(),
          path,
        ).toBeVisible();
        await expectNoBlockingViolations(page);
      }
      expect(fragments).toEqual([]);
    });

    test("markdown specimen page passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      // docs/guides/markdown-specimen.md renders every pipeline construct
      // on one page; this is the only sweep that sees real mermaid output
      // and real color-contrast for all of them.
      await page.goto(
        "/donaldgifford/docz-site/pages/guides/markdown-specimen.md",
      );
      await expect(
        page.getByRole("heading", {
          level: 1,
          name: "Markdown rendering specimen",
        }),
      ).toBeVisible();
      await expect(page.locator("figure.mermaid-figure svg")).toHaveCount(3, {
        timeout: 15_000,
      });
      await expectNoBlockingViolations(page);
    });

    test("repos and type page pass full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      await page.goto("/repos");
      await expect(
        page.getByRole("heading", { name: "Repositories" }),
      ).toBeVisible();
      await expectNoBlockingViolations(page);

      await page.goto("/donaldgifford/docz-site/design");
      await expect(page.getByRole("table")).toBeVisible();
      await expectNoBlockingViolations(page);
    });

    test("ingest status passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      await page.addInitScript(() => {
        sessionStorage.setItem("docz:e2e:admin", "1");
      });
      await page.goto("/admin/repos?show=all");
      await page.getByRole("button", { name: "Check for missed" }).click();
      const widgets = page.getByRole("row", { name: /acme\/widgets/ });
      await widgets.getByText(/^Details/).click();
      await expect(widgets.getByText(/non-built-in type/)).toBeVisible();
      await expectNoBlockingViolations(page);

      await page.getByRole("button", { name: "Remove acme/moved" }).click();
      const dialog = page.getByRole("dialog", { name: "Remove acme/moved?" });
      await arrived(dialog);
      await expectNoBlockingViolations(page);
      await page.keyboard.press("Escape");
      await expect(dialog).toHaveCount(0);

      await page.setViewportSize({ width: 360, height: 740 });
      await expect(page.getByRole("table")).toHaveCount(0);
      await expect(
        page.getByText("acme/widgets", { exact: true }),
      ).toBeVisible();
      await expectNoBlockingViolations(page);
    });

    // The frame's other states (DESIGN-0028 §6): the icon rail, a
    // type's popover on it, and the sheet on a narrow screen.
    test("the icon rail and its popover pass full-rule axe", async ({
      page,
    }) => {
      await useShellMode(page, appearance);
      await page.goto("/donaldgifford/docz-site/design/DESIGN-0001");
      const sidebar = page.getByRole("navigation", {
        name: "docz navigation",
      });
      await expect(sidebar.getByRole("link", { name: "Home" })).toBeVisible();

      await page
        .getByRole("button", { name: "Toggle Sidebar" })
        .first()
        .click();
      const type = sidebar.getByRole("button", { name: "design" });
      await expect(type).toBeVisible();
      await expectNoBlockingViolations(page);

      await type.click();
      const popover = page.getByRole("dialog", { name: "design" });
      await expect(
        popover.getByRole("link", { name: /^DESIGN-0001/ }),
      ).toBeVisible();
      await arrived(popover);
      await expectNoBlockingViolations(page);
    });

    test("the sidebar's sheet passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      await page.setViewportSize({ width: 360, height: 740 });
      await page.goto("/donaldgifford/docz-site/design/DESIGN-0001");
      await expect(
        page.getByRole("heading", {
          level: 1,
          name: "docz-site: cross-repo docz reader and search UI",
        }),
      ).toBeVisible();
      await expectNoBlockingViolations(page);

      await page.getByRole("button", { name: "Toggle Sidebar" }).click();
      await expect(
        page
          .getByRole("navigation", { name: "docz navigation" })
          .getByRole("link", { name: "Directory" }),
      ).toBeVisible();
      await expectNoBlockingViolations(page);
    });

    test("login, outside the frame, passes full-rule axe", async ({ page }) => {
      await useShellMode(page, appearance);
      await page.goto("/login");
      await expect(
        page.getByRole("link", { name: "Continue with GitHub" }),
      ).toBeVisible();
      await expectNoBlockingViolations(page);
    });
  });
}
