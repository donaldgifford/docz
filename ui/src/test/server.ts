import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";

import { getDoczApiMock } from "@/api/__generated__/docz-api.msw";
import { demoOrgHandlers } from "@/mocks/fixtures";

// One MSW node server for the whole suite: curated demo-org fixtures
// (real docz markdown) first, generated faker handlers as the
// fallback for everything else. Tests override per-case with
// `server.use(...)`; setup.ts resets between tests.
export const server = setupServer(...demoOrgHandlers, ...getDoczApiMock());

/**
 * failDocLayouts makes every document's layout model a 500, so a test
 * reaches the reader's flat render, the fallback for a layout that does
 * not load (IMPL-0036 Phase 5).
 */
export function failDocLayouts(): void {
  server.use(
    http.get("*/api/v1/repos/:owner/:name/types/:type/docs/:docId/layout", () =>
      HttpResponse.json({ error: "boom" }, { status: 500 }),
    ),
  );
}
