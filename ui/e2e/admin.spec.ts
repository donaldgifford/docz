import { expect, test, type Page } from "@playwright/test";

/*
 * The ingest page (DESIGN-0031 §9) against the mock docz-api in
 * src/mocks/admin.ts, whose check and ingests really take a moment. The
 * demo session is a reader's; the flag makes it an admin's.
 */

async function signInAsAdmin(page: Page): Promise<void> {
  await page.addInitScript(() => {
    sessionStorage.setItem("docz:e2e:admin", "1");
  });
}

test("check, ingest one, and see it leave, all from the keyboard", async ({
  page,
}) => {
  await signInAsAdmin(page);
  await page.goto("/repos");
  const entry = page
    .getByRole("navigation", { name: "docz navigation" })
    .getByRole("link", { name: "Ingest status" });
  await entry.focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/admin\/repos$/);
  await expect(page.getByText("A check has not been run yet")).toBeVisible();
  await expect(page.getByText("acme/widgets", { exact: true })).toHaveCount(0);

  const check = page.getByRole("button", { name: "Check for missed" });
  await check.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("acme/widgets", { exact: true })).toBeVisible();
  await expect(check).toBeFocused();

  const ingest = page.getByRole("button", { name: "Ingest acme/widgets" });
  await ingest.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("acme/widgets is queued.")).toBeVisible();
  await expect(ingest).toHaveCount(0);
  await expect(
    page.getByRole("region", { name: "Repositories" }),
  ).toBeFocused();

  // One segment is in the Tab order, and the arrows move between them.
  await page.getByRole("tab", { name: /^Needs attention/ }).focus();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/show=all/);
  await expect(
    page.getByRole("row", { name: /acme\/widgets.*Ingested/ }),
  ).toBeVisible();

  const remove = page.getByRole("button", { name: "Remove acme/moved" });
  await remove.focus();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Remove acme/moved?" });
  await expect(dialog).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(remove).toBeFocused();
});

test("a reader gets no entry and none of the page's code", async ({ page }) => {
  const scripts: string[] = [];
  page.on("request", (request) => {
    if (request.url().includes("admin-repos")) {
      scripts.push(request.url());
    }
  });
  await page.goto("/repos");
  await expect(
    page.getByRole("button", { name: "Account: donaldgifford" }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Ingest status" })).toHaveCount(
    0,
  );
  expect(scripts).toEqual([]);

  // Typing the address loads the page, which says no.
  await page.goto("/admin/repos");
  await expect(
    page.getByText("You don't have access to this page"),
  ).toBeVisible();
  expect(scripts).not.toEqual([]);
});
