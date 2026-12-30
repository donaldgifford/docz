import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

import type { Page } from "@playwright/test";

/** Full-rule axe, contrast included: no serious or critical violation. */
export async function expectNoBlockingViolations(page: Page): Promise<void> {
  const results = await new AxeBuilder({ page }).analyze();
  const blocking = results.violations.filter(
    (violation) =>
      violation.impact === "serious" || violation.impact === "critical",
  );
  expect(
    blocking.map((violation) => ({
      id: violation.id,
      impact: violation.impact,
      nodes: violation.nodes.map((node) => node.html),
    })),
  ).toEqual([]);
}

/** A document's docz-html fragment, which the reader no longer asks for. */
const FRAGMENT =
  /\/api\/v1\/repos\/[^/]+\/[^/]+\/types\/[^/]+\/docs\/[^/]+\/html(\?|$)/;

/**
 * watchFragmentRequests records every request the page makes for a
 * document's fragment (IMPL-0036 Phase 7). Call it before the first
 * navigation, and hold what it returns to an empty list at the end.
 */
export function watchFragmentRequests(page: Page): string[] {
  const seen: string[] = [];
  page.on("request", (request) => {
    if (FRAGMENT.test(request.url())) {
      seen.push(request.url());
    }
  });
  return seen;
}

/**
 * forbidFragmentRequests holds every test of the spec that calls it, at
 * its top level, to no request for a document's fragment.
 */
export function forbidFragmentRequests(): void {
  let seen: string[] = [];
  test.beforeEach(({ page }) => {
    seen = watchFragmentRequests(page);
  });
  test.afterEach(() => {
    expect(seen).toEqual([]);
  });
}
