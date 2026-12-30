import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { DocumentView } from "@/layout/document-view";
import { DEMO_DOCS, DEMO_LAYOUTS } from "@/mocks/fixtures";
import { preprocessDoczMarkdown } from "@/markdown/preprocess";
import { renderMarkdown } from "@/markdown/processor";

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(() => Promise.reject(new Error("jsdom"))),
  },
}));

async function mount(key: string, drawers = {}) {
  const layout = DEMO_LAYOUTS[key];
  const doc = DEMO_DOCS.find((d) => `${d.repo}/${d.doc_id}` === key);
  if (layout === undefined || doc?.raw_md === undefined) {
    throw new Error(`no demo document ${key}`);
  }
  const { blocks = [] } = await renderMarkdown(
    preprocessDoczMarkdown(doc.raw_md, {
      stripLeadingH1: true,
      preserveLines: true,
    }),
    { lines: true },
  );
  const view = render(
    <MemoryRouter>
      <DocumentView layout={layout} blocks={blocks} drawers={drawers} />
    </MemoryRouter>,
  );
  return { layout, blocks, ...view };
}

describe("DocumentView", () => {
  it.each(DEMO_DOCS.map((doc) => `${doc.repo}/${doc.doc_id}`))(
    "draws %s as one section per section of the model",
    async (key) => {
      const { layout, blocks, container } = await mount(key);
      const sections = [...container.querySelectorAll("section[data-section]")];
      expect(sections.map((el) => el.getAttribute("data-section"))).toEqual(
        layout.sections.map((section) => section.id),
      );
      // Every section is text until its component exists.
      for (const el of sections) {
        expect(el).toHaveAttribute("data-component", "text");
      }
      // Nothing the pipeline rendered is lost: one element per block.
      expect(
        container.querySelectorAll("section[data-section] > *"),
      ).toHaveLength(blocks.length);
    },
  );

  it("puts each H2 in the section it opens", async () => {
    const { layout, container } = await mount(
      "donaldgifford/docz-site/IMPL-0001",
    );
    for (const section of layout.sections) {
      const el = container.querySelector(
        `section[data-section="${section.id}"]`,
      );
      const h2 = section.headings.find((heading) => heading.id === section.id);
      if (h2 === undefined) {
        expect(el).toHaveAttribute("id", section.id);
        continue;
      }
      expect(el).not.toHaveAttribute("id");
      expect(el?.querySelector("h2")).toHaveTextContent(h2.text);
      expect(el?.querySelector("h2")).toHaveAttribute(
        "data-line",
        String(h2.line),
      );
    }
  });

  it("hands a section to the drawer its component names", async () => {
    await mount("donaldgifford/docz-site/IMPL-0001", {
      phases: () => <p>phase cards</p>,
    });
    const drawn = screen.getByText("phase cards").closest("section");
    expect(drawn).toHaveAttribute("data-section", "implementation-phases");
    expect(drawn).toHaveAttribute("data-component", "phases");
    expect(drawn?.querySelector("h3")).toBeNull();
  });

  it("draws a section as text when its drawer cannot lay it out", async () => {
    const { container } = await mount("donaldgifford/docz-site/IMPL-0001", {
      phases: () => undefined,
    });
    const section = container.querySelector(
      'section[data-section="implementation-phases"]',
    );
    expect(section).toHaveAttribute("data-component", "text");
    expect(section?.querySelector("h3")).not.toBeNull();
  });

  it("draws a component it does not know as text", async () => {
    // The model names sixteen components; the view may know fewer, and a
    // newer docz-api may name one this build has never heard of.
    const { container } = await mount("donaldgifford/docz-site/RUNBOOK-0001", {
      "not-a-component": () => <p>never drawn</p>,
    });
    const components = [
      ...container.querySelectorAll("section[data-section]"),
    ].map((el) => el.getAttribute("data-component"));
    expect(components.length).toBeGreaterThan(0);
    expect(new Set(components)).toEqual(new Set(["text"]));
    expect(screen.queryByText("never drawn")).toBeNull();
  });
});
