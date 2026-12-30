/*
 * The XSS gate for the document view (DESIGN-0032 §4, IMPL-0036 Phase 7).
 * Every payload in mocks/content/xss-payloads.json is a document here,
 * written into each place a component draws from (the lead paragraph, a
 * scope card, a phase's tasks and criteria, a question's options), and
 * drawn by DocumentView from the model docz-api's own builder gives that
 * document (hostile-layouts.json, TestUIHostileLayouts). Nothing
 * executable may survive: no script-capable element, no event handler, no
 * scriptable URL, and no style attribute the document wrote. If a
 * component or pipeline change breaks this suite, the change is wrong,
 * not the test.
 */
import { fireEvent, render } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { DocumentView } from "@/layout/document-view";
import { headingIds, splitSummary } from "@/layout/place";
import hostile from "@/mocks/__generated__/hostile-layouts.json";
import payloadList from "@/mocks/content/xss-payloads.json";
import { preprocessDoczMarkdown } from "@/markdown/preprocess";
import { renderMarkdown } from "@/markdown/processor";

import type { DocumentLayout } from "@/api/__generated__/docz-api.schemas";

const pending = vi.hoisted(() => () => new Promise<never>(() => undefined));
vi.mock("mermaid", () => ({
  default: { initialize: vi.fn(), render: vi.fn(pending) },
}));

interface Hostile {
  raw_md: string;
  layout: DocumentLayout;
}

const DOCS = hostile as unknown as Readonly<
  Record<string, Hostile | undefined>
>;
// [name, markdown] pairs, shared with TestUIHostileLayouts.
const NAMES = (payloadList as [string, string][]).map(([name]) => name);

const FORBIDDEN =
  "script, iframe, object, embed, svg, foreignObject, math, style, form, link, meta, base";

const URL_ATTRIBUTES = ["href", "src", "xlink:href", "action", "formaction"];

/**
 * An icon a design-system part drew. The sanitizer drops every svg a
 * document writes and every class but its own short list, so neither the
 * element nor the class can come from the document.
 */
function isPartIcon(el: Element): boolean {
  return (
    el.tagName.toLowerCase() === "svg" &&
    el.classList.contains("tabler-icon") &&
    el.querySelector(FORBIDDEN) === null
  );
}

/**
 * A style a part or Shiki wrote: a progress bar's width, a collapsible
 * panel's height, Base UI's hidden checkbox input, a token's colour. The
 * sanitizer drops `data-slot` and an input's `aria-*`, and prefixes every
 * id a document writes, so none of these marks can be the document's.
 */
function isOwnStyle(el: Element): boolean {
  const slot = el.getAttribute("data-slot");
  return (
    slot === "progress-bar" ||
    slot === "collapsible-panel" ||
    (el.tagName === "INPUT" &&
      el.getAttribute("aria-hidden") === "true" &&
      el.id.startsWith("base-ui-")) ||
    el.closest("pre.shiki") !== null
  );
}

function assertNeutralized(container: HTMLElement): void {
  const forbidden = [...container.querySelectorAll(FORBIDDEN)].filter(
    (el) => !isPartIcon(el) && el.closest("svg.tabler-icon") === null,
  );
  expect(forbidden.map((el) => el.outerHTML)).toEqual([]);

  for (const el of container.querySelectorAll("*")) {
    for (const attr of el.attributes) {
      expect(attr.name, `${el.tagName} carries ${attr.name}`).not.toMatch(
        /^on/i,
      );
      if (attr.name === "style") {
        expect(isOwnStyle(el), `${el.tagName} carries a style`).toBe(true);
      }
      if (URL_ATTRIBUTES.includes(attr.name)) {
        expect(
          attr.value.trim().toLowerCase(),
          `${el.tagName} ${attr.name} keeps a scriptable URL`,
        ).not.toMatch(/^(javascript|data|vbscript):/);
      }
    }
  }
}

async function mount(doc: Hostile) {
  // As routes/doc.tsx renders one: the header takes the lead paragraph.
  const rendered = await renderMarkdown(
    preprocessDoczMarkdown(doc.raw_md, {
      stripLeadingH1: true,
      preserveLines: true,
    }),
    { lines: true, headingIds: headingIds(doc.layout) },
  );
  const { summary, body } = splitSummary(doc.layout, rendered.blocks ?? []);
  const { container } = render(
    <MemoryRouter>
      <header>{summary.map((block) => block.node)}</header>
      <DocumentView layout={doc.layout} blocks={body} />
    </MemoryRouter>,
  );
  // A closed disclosure's content is not in the DOM.
  for (const trigger of container.querySelectorAll(
    '[data-slot="disclosure"] button[aria-expanded="false"]',
  )) {
    fireEvent.click(trigger);
  }
  return container;
}

describe("hostile documents stay inert in the document view", () => {
  it("has a document for every payload", () => {
    expect(Object.keys(DOCS).sort()).toEqual([...NAMES].sort());
  });

  it("draws the payloads inside components, not as text alone", async () => {
    const drawn = new Set<string>();
    for (const name of NAMES) {
      for (const section of DOCS[name]?.layout.sections ?? []) {
        drawn.add(section.component);
      }
    }
    expect([...drawn].sort()).toEqual(["phases", "questions", "scope", "text"]);
    const doc = DOCS["img onerror"];
    if (doc === undefined) {
      throw new Error("no document for img onerror");
    }
    const container = await mount(doc);
    expect(container.querySelector("[data-phase]")).not.toBeNull();
    expect(container.querySelector("[data-question]")).not.toBeNull();
    expect(container.querySelector("[data-card]")).not.toBeNull();
  });

  it.each(NAMES)("neutralizes %s", async (name) => {
    const doc = DOCS[name];
    if (doc === undefined) {
      throw new Error(`no document for ${name}`);
    }
    assertNeutralized(await mount(doc));
  });
});
