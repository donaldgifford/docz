/// <reference types="node" />
import { readFileSync } from "node:fs";

import { fireEvent, render } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { SECTION_DRAWERS } from "@/layout/components/drawers";
import { DocumentView, type SectionDrawers } from "@/layout/document-view";
import { corpus, renderCorpus } from "@/test/layout-corpus";
import { sourceFiles } from "@/test/source-tree";

import type { DocumentLayout } from "@/api/__generated__/docz-api.schemas";

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(() => Promise.reject(new Error("jsdom"))),
  },
}));

/*
 * A component places the pipeline's nodes and renders nothing itself
 * (IMPL-0036 Phase 6). Held over the whole corpus by drawing each
 * document twice, as text and with its components, and comparing: every
 * stamped node of the text is in the component view, on the same line,
 * holding the same text.
 */

/** Open every disclosure: a closed one's content is not in the DOM. */
function openAll(container: HTMLElement) {
  for (const trigger of container.querySelectorAll(
    '[data-slot="disclosure"] button[aria-expanded="false"]',
  )) {
    fireEvent.click(trigger);
  }
}

function text(el: Element): string {
  return el.textContent.replace(/\s+/g, " ").trim();
}

/** What a component may leave out, standing in for it some other way. */
function stoodInFor(el: Element, view: HTMLElement): boolean {
  // A rule between cards.
  if (el.tagName === "HR") {
    return true;
  }
  // A heading a part stands in for ("Tasks", "Success Criteria",
  // "Rollback"): the part carries its anchor.
  if (/^H[3-6]$/.test(el.tagName) && el.id !== "") {
    const stand = view.querySelector(`[id="${CSS.escape(el.id)}"]`);
    return stand !== null && !/^H[1-6]$/.test(stand.tagName);
  }
  return false;
}

/** The stamped nodes of the text view that the component view lost. */
function lost(flat: HTMLElement, view: HTMLElement): string[] {
  const byLine = new Map<string, Element[]>();
  for (const el of view.querySelectorAll("[data-line]")) {
    const line = el.getAttribute("data-line") ?? "";
    byLine.set(line, [...(byLine.get(line) ?? []), el]);
  }
  const missing: string[] = [];
  for (const el of flat.querySelectorAll("[data-line]")) {
    const line = el.getAttribute("data-line") ?? "";
    // A node is kept when one on its line holds its text. A list is
    // drawn by the component around the items it kept, so its items
    // answer for it.
    const want = text(el);
    const kept = (byLine.get(line) ?? []).some((candidate) =>
      text(candidate).includes(want),
    );
    const isList = el.tagName === "UL" || el.tagName === "OL";
    if (!kept && !isList && !stoodInFor(el, view)) {
      missing.push(
        `${line} <${el.tagName.toLowerCase()}> ${want.slice(0, 60)}`,
      );
    }
  }
  return missing;
}

async function drawBoth(name: string, drawers?: SectionDrawers) {
  const { layout, blocks } = await renderCorpus(name);
  const flat = render(
    <MemoryRouter>
      <DocumentView layout={layout} blocks={blocks} drawers={{}} />
    </MemoryRouter>,
  ).container;
  const view = render(
    <MemoryRouter>
      <DocumentView layout={layout} blocks={blocks} drawers={drawers} />
    </MemoryRouter>,
  ).container;
  openAll(view);
  return { flat, view };
}

const DOCS = corpus();

describe("the components keep the pipeline's nodes", () => {
  it("has a corpus to read", () => {
    expect(DOCS.length).toBeGreaterThan(80);
  });

  it("the check fails for a component that drops a node", async () => {
    const { flat, view } = await drawBoth("impl/synthetic-skipped", {
      phases: ({ blocks }) => blocks.slice(0, -1).map((block) => block.node),
    });
    expect(lost(flat, view).length).toBeGreaterThan(0);
  });

  it.each(DOCS.map((doc) => doc.name))("%s", async (name) => {
    const { flat, view } = await drawBoth(name);
    expect(view.querySelectorAll("[data-line]").length).toBeGreaterThan(0);
    expect(lost(flat, view)).toEqual([]);

    // Nothing is drawn twice: no block is on the page more often than
    // in the text view.
    for (const tag of ["p", "pre", "table"]) {
      expect(view.querySelectorAll(`${tag}[data-line]`)).toHaveLength(
        flat.querySelectorAll(`${tag}[data-line]`).length,
      );
    }
  });
});

describe("every component", () => {
  const models = DOCS.map((doc) => ({
    name: doc.name,
    layout: JSON.parse(readFileSync(doc.layout, "utf8")) as DocumentLayout,
  }));

  it.each(Object.keys(SECTION_DRAWERS))(
    "%s is drawn for a corpus document that has it",
    async (component) => {
      const found = models.find(({ layout }) =>
        layout.sections.some(
          (section) =>
            section.component === component && section.facts !== undefined,
        ),
      );
      if (found === undefined) {
        throw new Error(`no corpus document has a ${component} section`);
      }
      const { view } = await drawBoth(found.name);
      expect(
        view.querySelector(`section[data-component="${component}"]`),
      ).not.toBeNull();
    },
  );
});

describe("the component files", () => {
  const files = sourceFiles(/\.tsx?$/).filter(
    (file) =>
      file.path.startsWith("layout/components/") &&
      !/\.test\.tsx?$/.test(file.path),
  );

  it("are found", () => {
    expect(files.map((file) => file.path)).toContain(
      "layout/components/phases.tsx",
    );
  });

  it("draw a component for every name the model has but text", () => {
    const schema = JSON.parse(
      readFileSync("../api/layout.schema.json", "utf8"),
    ) as {
      $defs: { section: { properties: { component: { enum: string[] } } } };
    };
    const names = schema.$defs.section.properties.component.enum;
    expect(Object.keys(SECTION_DRAWERS).sort()).toEqual(
      names.filter((name) => name !== "text").sort(),
    );
  });

  it.each(files.map((file) => [file.path, file.text]))(
    "%s renders no markdown, sets no HTML, and has no colour or style of its own",
    (_, source) => {
      // The pipeline is the only renderer; a component sees its types.
      expect(source).not.toMatch(
        /import \{[^}]*\} from "@\/markdown\/processor"/,
      );
      expect(source).not.toMatch(
        /renderMarkdown|dangerouslySetInnerHTML|innerHTML/,
      );
      expect(source).not.toMatch(/\bstyle=/);
      expect(source).not.toMatch(/#[0-9a-fA-F]{3,8}\b|\b(?:rgb|hsl|oklch)a?\(/);
    },
  );
});
