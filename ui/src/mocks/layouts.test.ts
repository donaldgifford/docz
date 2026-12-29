import { describe, expect, it } from "vitest";

import { getDocLayout } from "@/api/__generated__/docz-api";
import { DEMO_DOCS, DEMO_LAYOUTS, RENDERING_DOC_KEY } from "@/mocks/fixtures";
import { failDocLayouts } from "@/test/server";

describe("the demo layouts", () => {
  it("has one for every demo document and the rendering fixture, and only those", () => {
    expect(Object.keys(DEMO_LAYOUTS).sort()).toEqual(
      [
        ...DEMO_DOCS.map((doc) => `${doc.repo}/${doc.doc_id}`),
        RENDERING_DOC_KEY,
      ].sort(),
    );
  });

  it.each(DEMO_DOCS.map((doc) => [doc.repo, doc.type, doc.doc_id]))(
    "serves %s %s %s as docz-api builds it",
    async (repo, type, docId) => {
      const [owner = "", name = ""] = repo.split("/");
      const res = await getDocLayout(owner, name, type, docId);
      expect(res.status).toBe(200);
      if (res.status !== 200) {
        return;
      }
      expect(res.data.schema_version).toBe(1);
      expect(res.data.header.id).toBe(docId);
      expect(res.data.sections.length).toBeGreaterThan(0);
      const ids = res.data.sections.map((section) => section.id);
      expect(new Set(ids).size).toBe(ids.length);
    },
  );

  it("answers 404 for a document the demo does not have", async () => {
    await expect(
      getDocLayout("donaldgifford", "docz-site", "design", "DESIGN-9999"),
    ).rejects.toThrow();
  });

  it("can be made to fail", async () => {
    failDocLayouts();
    await expect(
      getDocLayout("donaldgifford", "docz-site", "design", "DESIGN-0001"),
    ).rejects.toThrow();
  });
});
