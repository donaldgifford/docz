import { http, HttpResponse } from "msw";
import { setupWorker } from "msw/browser";

import { getDoczApiMock } from "@/api/__generated__/docz-api.msw";
import { adminHandlers } from "@/mocks/admin";
import { demoOrgHandlers } from "@/mocks/fixtures";

// e2e hook: MSW intercepts in-page before Playwright ever sees the
// request, so the 401 journey is driven by a sessionStorage flag the
// test sets instead of network-level interception.
const FORCE_401_FLAG = "docz:e2e:force-401";
const force401 = http.all("*/api/v1/*", () => {
  if (sessionStorage.getItem(FORCE_401_FLAG) === "1") {
    return HttpResponse.json({ error: "session required" }, { status: 401 });
  }
  return undefined; // fall through to the fixtures
});

// The ingest page is an admin's, and the demo session is a reader's.
// Under this flag the session holds docz:admin; without it docz-api's
// admin endpoints refuse, as they do for a reader. For e2e, and to see
// the page in `just dev-msw`.
const ADMIN_FLAG = "docz:e2e:admin";
const isAdminDemo = () => sessionStorage.getItem(ADMIN_FLAG) === "1";
const adminSession = http.get("*/api/v1/auth/session", () =>
  isAdminDemo()
    ? HttpResponse.json({
        provider: "github",
        subject: "1138",
        via: "cookie",
        scopes: ["docz:admin", "public:read"],
        login: "donaldgifford",
        email: "donald@demo.docz",
      })
    : undefined,
);
const refuseReader = http.all("*/api/v1/admin/*", () =>
  isAdminDemo()
    ? undefined
    : HttpResponse.json({ error: "forbidden" }, { status: 403 }),
);

// e2e hook: every document's layout model fails under this flag, so a
// spec reaches the reader's flat render, the fallback for a docz-api
// that does not serve the model (IMPL-0036 Phase 5).
const FAIL_LAYOUT_FLAG = "docz:e2e:fail-layout";
const failLayout = http.get(
  "*/api/v1/repos/:owner/:name/types/:type/docs/:docId/layout",
  () =>
    sessionStorage.getItem(FAIL_LAYOUT_FLAG) === "1"
      ? HttpResponse.json({ error: "boom" }, { status: 500 })
      : undefined,
);

// e2e hook: a rendering-pipeline fixture (alert + code chrome + two
// mermaid diagrams with hostile labels) served only under its flag,
// so the demo-org doc counts every other suite asserts stay stable.
const RENDERING_DOC_FLAG = "docz:e2e:rendering-doc";
const RENDERING_DOC_MD = [
  "# Rendering pipeline e2e fixture",
  "",
  "> [!WARNING]",
  "> Alert callouts render as admonitions.",
  "",
  "```go internal/ingest/parse.go",
  "func main() {}",
  "```",
  "",
  "```mermaid fig 1 - order flow",
  "flowchart TD",
  '  A["<img src=x onerror=alert(1)>"] --> B[Consumer]',
  "```",
  "",
  // The same payload, but the diagram first tries to lift the
  // protection that neutralizes it. `secure` (mermaid-block.tsx) is
  // what makes this config block inert; without it both flags flip and
  // the label materializes as a real <img> inside a foreignObject.
  "```mermaid fig 2 - hostile front matter",
  "---",
  "config:",
  "  htmlLabels: true",
  "  securityLevel: loose",
  "  flowchart:",
  "    htmlLabels: true",
  "---",
  "flowchart TD",
  '  C["<img src=x onerror=alert(2)>"] --> D[Sink]',
  "```",
].join("\n");
const renderingDoc = http.get(
  "*/api/v1/repos/donaldgifford/docz-site/types/design/docs/DESIGN-0777",
  () => {
    if (sessionStorage.getItem(RENDERING_DOC_FLAG) !== "1") {
      return undefined; // 404s through the fixtures
    }
    return HttpResponse.json({
      repo: "donaldgifford/docz-site",
      doc_id: "DESIGN-0777",
      type: "design",
      title: "Rendering pipeline e2e fixture",
      status: "Draft",
      author: "Donald Gifford",
      created: "2026-07-12",
      path: "docs/design/0777-rendering-pipeline-e2e-fixture.md",
      git_sha: "fixture-sha-design-0777",
      content_hash: "fixture-hash-design-0777",
      updated_at: "2026-07-12T00:00:00Z",
      confluence_url: "",
      raw_md: RENDERING_DOC_MD,
    });
  },
);

// Browser-side MSW worker for `just dev-msw` and the e2e build —
// curated demo-org fixtures (real docz markdown) first, generated
// faker handlers as the fallback, no docz-api needed. Loaded
// dynamically from main.tsx only when VITE_API_MODE=msw, so none of
// this reaches the production bundle.
export const worker = setupWorker(
  force401,
  failLayout,
  renderingDoc,
  adminSession,
  refuseReader,
  ...adminHandlers(),
  ...demoOrgHandlers,
  ...getDoczApiMock(),
);
