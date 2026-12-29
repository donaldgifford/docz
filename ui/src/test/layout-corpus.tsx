/// <reference types="node" />
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { basename, resolve } from "node:path";

import { render } from "@testing-library/react";
import { MemoryRouter } from "react-router";

import { DocumentView } from "@/layout/document-view";
import { headingIds, splitSummary } from "@/layout/place";
import { preprocessDoczMarkdown } from "@/markdown/preprocess";
import { renderMarkdown } from "@/markdown/processor";

import type {
  DocumentLayout,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";

/*
 * The documents pkg/layout's goldens cover, read from the repository in
 * place: each type package's corpus, the parity fixtures, and the
 * exporter's pages (pkg/layout/golden_test.go's `corpus`). A test draws
 * one as the reader does, from the golden model and the document's own
 * markdown, so a component is held to what docz-api really answers.
 */
const ROOT = resolve(process.cwd(), "..");
const TYPES = ["rfc", "adr", "design", "impl", "investigation", "runbook"];

export interface CorpusDoc {
  /** The golden's name under pkg/layout/testdata: `impl/grammar`. */
  name: string;
  markdown: string;
  layout: string;
  /** The Go writer's page for the same document. */
  page: string;
}

function entry(name: string, markdown: string): CorpusDoc {
  return {
    name,
    markdown,
    layout: resolve(ROOT, "pkg/layout/testdata", `${name}.layout.json`),
    page: resolve(ROOT, "pkg/export/html/testdata/golden", `${name}.html`),
  };
}

function markdownIn(dir: string): string[] {
  return readdirSync(dir)
    .filter((file) => file.endsWith(".md") && file !== "README.md")
    .sort();
}

/** Every document of the corpus that has a golden model. */
export function corpus(): CorpusDoc[] {
  const docs: CorpusDoc[] = [];
  for (const type of TYPES) {
    const dir = resolve(ROOT, "pkg", type, "testdata");
    for (const file of markdownIn(dir)) {
      docs.push(entry(`${type}/${basename(file, ".md")}`, resolve(dir, file)));
    }
  }
  const fixtures = resolve(ROOT, "test/parity/fixtures");
  for (const fixture of readdirSync(fixtures).sort()) {
    const docsDir = resolve(fixtures, fixture, "docs");
    if (!existsSync(docsDir)) {
      continue;
    }
    for (const type of readdirSync(docsDir).sort()) {
      const dir = resolve(docsDir, type);
      if (type === "templates" || !existsSync(resolve(dir, "README.md"))) {
        continue;
      }
      for (const file of markdownIn(dir)) {
        docs.push(
          entry(
            `parity/${fixture}-${type}-${basename(file, ".md")}`,
            resolve(dir, file),
          ),
        );
      }
    }
  }
  const pages = resolve(ROOT, "pkg/export/html/testdata/pages");
  for (const file of markdownIn(pages)) {
    docs.push(entry(`pages/${basename(file, ".md")}`, resolve(pages, file)));
  }
  return docs.filter((doc) => existsSync(doc.layout));
}

export function corpusDoc(name: string): CorpusDoc {
  const doc = corpus().find((candidate) => candidate.name === name);
  if (doc === undefined) {
    throw new Error(`no corpus document ${name}`);
  }
  return doc;
}

/** A document rendered as the reader renders one, for its model. */
export async function renderFor(source: string, layout: DocumentLayout) {
  const rendered = await renderMarkdown(
    preprocessDoczMarkdown(source, {
      stripLeadingH1: true,
      preserveLines: true,
    }),
    { lines: true, headingIds: headingIds(layout) },
  );
  return splitSummary(layout, rendered.blocks ?? []).body;
}

/** A corpus document rendered as the reader renders one. */
export async function renderCorpus(name: string) {
  const doc = corpusDoc(name);
  const layout = JSON.parse(readFileSync(doc.layout, "utf8")) as DocumentLayout;
  // The corpus has CRLF twins; docz-api's lines are of the LF document.
  const source = readFileSync(doc.markdown, "utf8").replace(/\r+\n/g, "\n");
  return { doc, layout, blocks: await renderFor(source, layout) };
}

/**
 * A document that is one section, drawn from facts written by hand: for
 * a shape of a component no corpus document has. `lines` are the
 * markdown's own, one-based.
 */
export async function mountSection(
  markdown: string,
  section: Pick<LayoutSection, "component" | "facts"> & Partial<LayoutSection>,
) {
  const count = markdown.split("\n").length;
  const layout: DocumentLayout = {
    schema_version: 1,
    inferred: false,
    header: {
      eyebrow: "docz",
      id: "X-0001",
      title: "A document",
      status: "Draft",
      author: "Test",
      created: "2026-03-04",
    },
    sections: [
      {
        id: "section",
        title: "Section",
        kind: section.component,
        lines: { start: 1, end: count },
        regions: [],
        headings: [],
        ...section,
      },
    ],
    problems: [],
  };
  const blocks = await renderFor(markdown, layout);
  const view = render(
    <MemoryRouter>
      <DocumentView layout={layout} blocks={blocks} />
    </MemoryRouter>,
  );
  return { layout, blocks, ...view };
}

/** A corpus document drawn by the document view, components and all. */
export async function mountCorpus(name: string) {
  const { doc, layout, blocks } = await renderCorpus(name);
  const view = render(
    <MemoryRouter>
      <DocumentView layout={layout} blocks={blocks} />
    </MemoryRouter>,
  );
  return { doc, layout, blocks, ...view };
}

/** The first section of a component in a mounted document. */
export function sectionOf(container: HTMLElement, component: string) {
  const el = container.querySelector<HTMLElement>(
    `section[data-component="${component}"]`,
  );
  if (el === null) {
    throw new Error(`no ${component} section was drawn`);
  }
  return el;
}
