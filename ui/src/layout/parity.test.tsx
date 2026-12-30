/// <reference types="node" />
import { existsSync, readFileSync } from "node:fs";

import { fireEvent, render } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import { DocumentView } from "@/layout/document-view";
import { corpus, renderCorpus } from "@/test/layout-corpus";

import type { DocumentLayout } from "@/api/__generated__/docz-api.schemas";

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(() => Promise.reject(new Error("jsdom"))),
  },
}));

/*
 * Two writers, one model (DESIGN-0032 §2, IMPL-0036 Phase 6). The Go
 * exporter and this view both lay a document out from pkg/layout's
 * model, in different markup. Each page is reduced here to the outline
 * the model decides: which of its headings are on the page, which
 * sections, what each component drew, every phase's count, and every
 * task's state. The two outlines must be equal for every document of the
 * corpus, read from pkg/layout/testdata and pkg/export/html/testdata in
 * place, so a rule one writer has and the other lacks fails here.
 *
 * What the reduction leaves out, because the Go page has no mark for it:
 * a risks table (the exporter tints cells and writes no element), and a
 * checklist's or a verification's boxes (the exporter writes them as the
 * same `ul.tasks` it writes for a task list in plain text).
 */

interface Outline {
  /** The model's heading ids that are on the page. */
  headings: string[];
  /** The model's section ids that are on the page. */
  sections: string[];
  /** What each component drew, by component name. */
  components: Record<string, string[]>;
  /** Each phase's "done/total", in order. */
  counts: string[];
  /** Every phase task's state, in order. */
  tasks: string[];
}

const VARIANT_LABELS: Record<string, string> = {
  "in scope": "scope",
  "out of scope": "scope",
  goals: "cards",
  "non-goals": "cards",
  positive: "consequences",
  negative: "consequences",
  neutral: "consequences",
};

function modelIds(layout: DocumentLayout) {
  const headings = new Map<string, string>();
  for (const section of layout.sections) {
    for (const heading of section.headings) {
      headings.set(heading.id, section.component);
    }
  }
  return headings;
}

function finish(
  root: ParentNode,
  layout: DocumentLayout,
  components: Record<string, string[]>,
  counts: string[],
  tasks: string[],
): Outline {
  const present = (id: string) =>
    root.querySelector(`[id="${CSS.escape(id)}"]`) !== null;
  return {
    headings: [...modelIds(layout).keys()].filter(present).sort(),
    sections: layout.sections
      .filter((section) => section.headings.some((h) => h.id === section.id))
      .map((section) => section.id)
      .filter(present),
    components: Object.fromEntries(
      Object.entries(components)
        .filter(([, marks]) => marks.length > 0)
        .sort(([a], [b]) => a.localeCompare(b)),
    ),
    counts,
    tasks,
  };
}

function push(into: Record<string, string[]>, name: string, mark: string) {
  (into[name] ??= []).push(mark);
}

/** The outline of the Go writer's page. */
function ofPage(html: string, layout: DocumentLayout): Outline {
  const root = new DOMParser().parseFromString(html, "text/html").body;
  const owner = modelIds(layout);
  const components: Record<string, string[]> = {};
  const counts: string[] = [];
  const tasks: string[] = [];

  for (const card of root.querySelectorAll(".card.phase")) {
    push(components, "phases", card.id);
    counts.push(
      (card.querySelector(".progress")?.textContent ?? "").replace(/\s+/g, ""),
    );
    for (const task of card.querySelectorAll("ul.tasks > li[data-state]")) {
      tasks.push(task.getAttribute("data-state") ?? "");
    }
  }
  for (const details of root.querySelectorAll("details.expand")) {
    const component = owner.get(details.id) ?? "?";
    push(
      components,
      component,
      component === "questions"
        ? `${details.id}:${details.hasAttribute("open") ? "open" : "resolved"}`
        : details.id,
    );
  }
  for (const card of root.querySelectorAll(".card:not(.phase)")) {
    const inGrid = card.parentElement?.classList.contains("grid") === true;
    const label = card.querySelector(":scope > p.card-label");
    const variant = ["ok", "bad", "neutral"].find((name) =>
      card.classList.contains(name),
    );
    if (inGrid && variant !== undefined && label !== null) {
      const name =
        owner.get(card.id) ??
        VARIANT_LABELS[label.textContent.trim().toLowerCase()] ??
        "?";
      push(components, name, variant);
    } else if (inGrid && variant === "ok") {
      push(components, "criteria", "criterion");
    } else if (inGrid) {
      push(
        components,
        "alternatives",
        card.classList.contains("accent") ? "chosen" : "alternative",
      );
    } else if (owner.get(card.id) === "findings") {
      push(components, "findings", card.id);
    } else {
      push(components, "last-verified", "record");
    }
  }
  for (const callout of root.querySelectorAll(
    ".callout:not(.ok):not(.bad):not(.admonition)",
  )) {
    if (callout.querySelector(":scope > .callout-title") === null) {
      push(components, "decision", "decision");
    }
  }
  for (const verdict of root.querySelectorAll(".verdict")) {
    const kind =
      ["yes", "no", "partial"].find((name) =>
        verdict.classList.contains(name),
      ) ?? "unknown";
    push(components, "verdict", kind === "partial" ? "inconclusive" : kind);
  }
  for (const step of root.querySelectorAll("ol.steps > li[id]")) {
    // A step's children are the step's own; the view marks the top level.
    if (step.parentElement?.closest("li") != null) {
      continue;
    }
    push(
      components,
      step.id.startsWith("step-s") ? "scenarios" : "procedures",
      step.id,
    );
  }
  return finish(root, layout, components, counts, tasks);
}

/** The outline of the document view. */
function ofView(root: HTMLElement, layout: DocumentLayout): Outline {
  const components: Record<string, string[]> = {};
  const counts: string[] = [];
  const tasks: string[] = [];
  const idOf = (el: Element) => el.querySelector("h3")?.id ?? el.id;

  for (const card of root.querySelectorAll("[data-phase]")) {
    push(components, "phases", idOf(card));
    counts.push(
      card.querySelector("[data-count]")?.getAttribute("data-count") ?? "",
    );
    // A task the model lists is a row in its state. A box the document
    // ticks anywhere else in the phase (under a task, or in a phase with
    // no tasks region) is the pipeline's own, checked or not, which the
    // exporter writes as done or open. One under a task the model lists
    // is not counted: the exporter writes a task's first line only, so
    // what is nested under it is on this page and not on that one.
    for (const item of card.querySelectorAll("li")) {
      const state = item.getAttribute("data-state");
      const box = item.querySelector<HTMLInputElement>(
        ":scope > input[type=checkbox], :scope > p > input[type=checkbox]",
      );
      if (state !== null) {
        tasks.push(state);
      } else if (box !== null && item.closest("li[data-task]") === null) {
        tasks.push(box.checked ? "done" : "open");
      }
    }
  }
  for (const question of root.querySelectorAll("[data-question]")) {
    push(
      components,
      "questions",
      `${question.id}:${question.hasAttribute("data-resolved") ? "resolved" : "open"}`,
    );
  }
  for (const scenario of root.querySelectorAll("[data-scenario]")) {
    push(components, "scenarios", scenario.id);
  }
  for (const card of root.querySelectorAll("[data-card]")) {
    const section = card.closest("section[data-component]");
    push(
      components,
      section?.getAttribute("data-component") ?? "?",
      card.getAttribute("data-variant") ?? "",
    );
  }
  for (const row of root.querySelectorAll(
    'section[data-component="criteria"] ul.doc-part-list > li',
  )) {
    push(components, "criteria", row.tagName === "LI" ? "criterion" : "");
  }
  for (const card of root.querySelectorAll(
    'section[data-component="alternatives"] [data-slot="card"]',
  )) {
    push(
      components,
      "alternatives",
      card.hasAttribute("data-chosen") ? "chosen" : "alternative",
    );
  }
  for (const card of root.querySelectorAll("[data-finding]")) {
    push(components, "findings", idOf(card));
  }
  root.querySelectorAll("[data-last-verified]").forEach(() => {
    push(components, "last-verified", "record");
  });
  root.querySelectorAll("[data-decision]").forEach(() => {
    push(components, "decision", "decision");
  });
  for (const verdict of root.querySelectorAll("[data-verdict]")) {
    push(components, "verdict", verdict.getAttribute("data-verdict") ?? "");
  }
  for (const step of root.querySelectorAll("li[data-step]")) {
    push(
      components,
      step.id.startsWith("step-s") ? "scenarios" : "procedures",
      step.id,
    );
  }
  return finish(root, layout, components, counts, tasks);
}

const DOCS = corpus().filter((doc) => existsSync(doc.page));

describe("the view and the Go writer's page have one outline", () => {
  it("reads the whole corpus", () => {
    expect(DOCS.length).toBeGreaterThan(80);
    expect(DOCS.length).toBe(corpus().length);
  });

  it.each(DOCS.map((doc) => doc.name))("%s", async (name) => {
    const { doc, layout, blocks } = await renderCorpus(name);
    const { container } = render(
      <MemoryRouter>
        <DocumentView layout={layout} blocks={blocks} />
      </MemoryRouter>,
    );
    // A closed disclosure's content is not in the DOM.
    for (const trigger of container.querySelectorAll(
      '[data-slot="disclosure"] button[aria-expanded="false"]',
    )) {
      fireEvent.click(trigger);
    }
    expect(ofView(container, layout)).toEqual(
      ofPage(readFileSync(doc.page, "utf8"), layout),
    );
  });
});
