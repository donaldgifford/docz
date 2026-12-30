import { expect, test } from "@playwright/test";

import { SHELL_MODES, useShellMode } from "./appearances";
import { expectNoBlockingViolations, watchFragmentRequests } from "./checks";

/*
 * The reader's document view in a browser (DESIGN-0032 §4, IMPL-0036
 * Phase 5): each document is the site's own markdown render, cut into
 * the sections of docz-api's layout model (layouts.json, written by
 * docz-api's own builder), with the rail built from the same model and
 * each typed section drawn by its component (Phase 6). No test may see a
 * request for a document's fragment (Phase 7). Runs once per shell mode.
 */

const SITE = "/donaldgifford/docz-site";
const API = "/donaldgifford/docz-api";

for (const shell of SHELL_MODES) {
  test.describe(shell.label, () => {
    let fragments: string[] = [];

    test.beforeEach(async ({ page }) => {
      await useShellMode(page, shell);
      fragments = watchFragmentRequests(page);
    });

    test.afterEach(() => {
      expect(fragments).toEqual([]);
    });

    test("a document is its model's sections, with a rail that follows", async ({
      page,
    }) => {
      await page.setViewportSize({ width: 1400, height: 800 });
      await page.goto(`${SITE}/design/DESIGN-0001`);
      const view = page.getByTestId("document-view");
      await expect(view).toBeVisible();
      await expect(page.locator("html")).toHaveAttribute(
        "data-mode",
        shell.mode,
      );
      await expect(page.locator(".docz-page")).toHaveAttribute(
        "data-theme",
        "docz",
      );
      expect(
        await view.locator("section[data-section]").count(),
      ).toBeGreaterThan(5);

      // The rail lists the sections; each entry has its heading.
      const rail = page
        .getByRole("navigation", { name: "On this page" })
        .first();
      await expect(rail).toBeVisible();
      const links = rail.getByRole("link");
      expect(await links.count()).toBeGreaterThan(5);
      for (const href of await links.evaluateAll((els) =>
        els.map((el) => el.getAttribute("href") ?? ""),
      )) {
        await expect(page.locator(`[id="${href.slice(1)}"]`)).toHaveCount(1);
      }

      // Scrolling to a section makes its entry the current one.
      const target = rail.getByRole("link", { name: "Testing Strategy" });
      await target.click();
      await expect(page).toHaveURL(/#testing-strategy$/);
      await expect(page.locator("#testing-strategy")).toBeInViewport();
      await expect(target).toHaveAttribute("aria-current", "location");
    });

    test("every demo document has a rail that follows the scroll position", async ({
      page,
    }) => {
      await page.setViewportSize({ width: 1400, height: 800 });
      for (const path of [
        `${SITE}/design/DESIGN-0001`,
        `${SITE}/impl/IMPL-0001`,
        `${SITE}/runbook/RUNBOOK-0001`,
        `${API}/design/DESIGN-0001`,
        `${API}/design/DESIGN-0002`,
        `${API}/rfc/RFC-0001`,
      ]) {
        await page.goto(path);
        const view = page.getByTestId("document-view");
        await expect(view).toBeVisible();
        const rail = page
          .getByRole("navigation", { name: "On this page" })
          .first();
        await expect(rail).toBeVisible();

        // Put the second section's heading at the top of the page, as a
        // reader scrolling to it would.
        const id = await view
          .locator("section[data-section]")
          .nth(1)
          .getAttribute("data-section");
        expect(id, path).not.toBeNull();
        await page.locator(`[id="${id ?? ""}"]`).evaluate((el) => {
          el.scrollIntoView({ block: "start", behavior: "instant" });
        });
        await expect(
          rail.locator(`a[href="#${id ?? ""}"]`),
          path,
        ).toHaveAttribute("aria-current", "location");
      }
    });

    test("below 1181px the rail is a disclosure above the article", async ({
      page,
    }) => {
      await page.setViewportSize({ width: 1000, height: 800 });
      // A document with no diagram: one drawn late above the target
      // would move it after the browser scrolled there.
      await page.goto(`${SITE}/design/DESIGN-0001`);
      await expect(page.getByTestId("document-view")).toBeVisible();
      await expect(
        page.getByRole("navigation", { name: "On this page" }),
      ).toBeHidden();

      const trigger = page.getByRole("button", { name: /^On this page/ });
      await expect(trigger).toBeVisible();
      await trigger.click();
      const list = page.getByRole("navigation", { name: "Sections" });
      await expect(list).toBeVisible();
      // The panel opens with an animation; a link followed while it is
      // still growing would be aimed at where the heading was.
      await page.evaluate(() =>
        Promise.all(document.getAnimations().map((a) => a.finished)),
      );
      await list.getByRole("link", { name: "Testing Strategy" }).click();
      await expect(page).toHaveURL(/#testing-strategy$/);
      await expect(page.locator("#testing-strategy")).toBeInViewport();
    });

    test("with the layout failing a document renders flat, with a rail", async ({
      page,
    }) => {
      await page.setViewportSize({ width: 1400, height: 800 });
      await page.addInitScript(() => {
        sessionStorage.setItem("docz:e2e:fail-layout", "1");
      });
      for (const path of [
        `${SITE}/design/DESIGN-0001`,
        `${SITE}/impl/IMPL-0001`,
        `${SITE}/runbook/RUNBOOK-0001`,
        `${API}/rfc/RFC-0001`,
      ]) {
        await page.goto(path);
        await expect(
          page.locator("article.doc-prose h2").first(),
        ).toBeVisible();
        await expect(page.getByTestId("document-view")).toHaveCount(0);
        await expect(page.getByRole("alert")).toHaveCount(0);
        const rail = page
          .getByRole("navigation", { name: "On this page" })
          .first();
        await expect(rail.getByRole("link").first()).toBeVisible();
      }
    });

    test("an old ?tab= link lands on the tab's section", async ({ page }) => {
      await page.goto(`${SITE}/design/DESIGN-0001?tab=testing`);
      await expect(page).toHaveURL(
        new RegExp(`${SITE}/design/DESIGN-0001#testing-strategy$`),
      );
      await expect(page.locator("#testing-strategy")).toBeInViewport();
    });

    test("a link to a heading lands on it", async ({ page }) => {
      await page.goto(`${SITE}/design/DESIGN-0001#open-questions`);
      await expect(page.locator("#open-questions")).toBeInViewport();
    });

    test("a widget draws and a diagram renders with the site's mermaid", async ({
      page,
    }) => {
      await page.goto(`${SITE}/runbook/RUNBOOK-0001`);
      const view = page.getByTestId("document-view");
      await expect(
        view.locator('figure.widget[data-widget="flow"]'),
      ).toContainText("Restart");
      await expect(view.locator("figure.mermaid-figure svg")).toHaveCount(1, {
        timeout: 15_000,
      });
      expect(await view.locator("foreignObject").count()).toBe(0);
    });

    test("the task filter shows the open or the done tasks", async ({
      page,
    }) => {
      await page.goto(`${SITE}/impl/IMPL-0001`);
      const phases = page
        .getByTestId("document-view")
        .locator('section[data-component="phases"]');
      const tasks = phases.locator("li[data-task]");
      await expect(tasks.first()).toBeVisible();
      const all = await tasks.count();
      expect(all).toBeGreaterThan(20);
      const done = await phases
        .locator('li[data-task][data-state="done"]')
        .count();

      const filter = phases.getByRole("tablist", { name: "Tasks shown" });
      await filter.getByRole("tab", { name: "Done" }).click();
      await expect(tasks).toHaveCount(done);
      await filter.getByRole("tab", { name: "Open" }).click();
      await expect(tasks).toHaveCount(all - done);
      await expectNoBlockingViolations(page);
      await filter.getByRole("tab", { name: "All" }).click();
      await expect(tasks).toHaveCount(all);
      await expectNoBlockingViolations(page);
    });

    test("a resolved question opens to its options and its resolution", async ({
      page,
    }) => {
      await page.goto(`${API}/design/DESIGN-0001`);
      const questions = page
        .getByTestId("document-view")
        .locator('section[data-component="questions"]');
      await expect(questions.locator("[data-question]").first()).toBeVisible();
      await expect(questions.getByTestId("questions-count")).toBeVisible();

      // An open question shows its options; a resolved one is closed.
      const open = questions.locator("[data-question]:not([data-resolved])");
      await expect(
        open.first().locator("li[data-option]").first(),
      ).toBeVisible();
      const resolved = questions
        .locator("[data-question][data-resolved]")
        .first();
      await expect(resolved.locator("[data-resolution]")).toHaveCount(0);
      await resolved.getByRole("button").first().click();
      await expect(resolved.locator("[data-resolution]").first()).toBeVisible();
      await page.evaluate(() =>
        Promise.all(document.getAnimations().map((a) => a.finished)),
      );
      await expectNoBlockingViolations(page);
    });

    test("a runbook's procedure and its record pass full-rule axe", async ({
      page,
    }) => {
      await page.goto(`${SITE}/runbook/RUNBOOK-0001`);
      const view = page.getByTestId("document-view");
      await expect(view.locator("li[data-step]").first()).toBeVisible();
      await expect(view.locator("[data-last-verified]")).toBeVisible();
      await expect(view.locator("figure.mermaid-figure svg")).toHaveCount(1, {
        timeout: 15_000,
      });
      await expectNoBlockingViolations(page);
    });

    test("a link to a sibling document routes in-app", async ({ page }) => {
      await page.goto(`${API}/rfc/RFC-0001`);
      const view = page.getByTestId("document-view");
      await expect(view).toBeVisible();
      // A full navigation would reload the page and drop this marker.
      await page.evaluate(() => {
        (window as unknown as { marker: boolean }).marker = true;
      });
      await view
        .locator('a[href="/donaldgifford/docz-api/design/DESIGN-0002"]')
        .first()
        .click();
      await expect(page).toHaveURL(`${API}/design/DESIGN-0002`);
      await expect(page.getByText("DESIGN / 0002")).toBeVisible();
      expect(
        await page.evaluate(
          () => (window as unknown as { marker?: boolean }).marker,
        ),
      ).toBe(true);
    });
  });
}
