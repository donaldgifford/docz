/*
 * A stand-in for pkg/layout (DESIGN-0032 §2): the mockup cuts the demo
 * document into sections and facts in TypeScript, crudely, so the page
 * has a model to draw. The real one is computed in Go.
 */
import { preprocessDoczMarkdown } from "@/markdown/preprocess";

export interface Task {
  state: "done" | "open" | "deferred";
  text: string;
  note?: string;
}
export interface Phase {
  id: string;
  title: string;
  intro: string;
  tasks: Task[];
  criteria: string;
  done: number;
  total: number;
}
export interface QuestionFact {
  number: number;
  title: string;
  options: { letter: string; text: string; recommended: boolean }[];
  resolution: string;
}
export interface Section {
  id: string;
  title: string;
  component: "text" | "scope" | "phases" | "questions";
  body: string;
  scope?: { inScope: string; outOfScope: string };
  intro?: string;
  phases?: Phase[];
  questions?: QuestionFact[];
}
export interface Layout {
  summary: string;
  sections: Section[];
}

const slug = (s: string) =>
  s.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "");

/** Split on a heading level, outside fences. */
function cut(md: string, marks: string): { title: string; body: string }[] {
  const out: { title: string; body: string }[] = [{ title: "", body: "" }];
  let fenced = false;
  for (const line of md.split("\n")) {
    if (/^\s*(```|~~~)/.test(line)) fenced = !fenced;
    if (!fenced && line.startsWith(marks + " ")) {
      out.push({ title: line.slice(marks.length + 1).trim(), body: "" });
    } else {
      out[out.length - 1]!.body += line + "\n";
    }
  }
  return out;
}

function tasks(md: string): Task[] {
  const items: Task[] = [];
  for (const line of md.split("\n")) {
    const m = /^- \[( |x|X|-)\] (.*)$/.exec(line);
    if (m !== null) {
      items.push({ state: m[1] === " " ? "open" : m[1] === "-" ? "deferred" : "done", text: m[2]! });
    } else if (items.length > 0 && /^\s+\S/.test(line)) {
      items[items.length - 1]!.text += "\n" + line.trim();
    }
  }
  return items;
}

/*
 * The demo plan is finished; a finished plan shows one state. So the
 * mockup reopens its later phases and swaps in three questions written
 * in the open-questions grammar.
 */
const QUESTIONS: QuestionFact[] = [
  {
    number: 1,
    title: "Where are the fonts served from?",
    options: [
      { letter: "a", text: "Self-hosted `@fontsource` packages; no third-party requests.", recommended: true },
      { letter: "b", text: "A font CDN, with a preconnect.", recommended: false },
    ],
    resolution: "Resolved 2026-07-10: (a). Versioned by Renovate, and the site makes no outside request.",
  },
  {
    number: 2,
    title: "What serves the built site in production?",
    options: [
      { letter: "a", text: "A small `Bun.serve` server on the Bun base image.", recommended: true },
      { letter: "b", text: "nginx with precompressed assets.", recommended: false },
      { letter: "c", text: "Other.", recommended: false },
    ],
    resolution: "",
  },
  {
    number: 3,
    title: "What backs the Playwright suite?",
    options: [
      { letter: "a", text: "`vite preview` of an MSW-enabled build.", recommended: true },
      { letter: "b", text: "The compose stack, with a real docz-api.", recommended: false },
    ],
    resolution: "",
  },
];

export function buildLayout(raw: string): Layout {
  // The demo separates its phases with thematic breaks; the cards do that here.
  const md = preprocessDoczMarkdown(raw, { stripLeadingH1: true }).replace(/^---\s*$/gm, "");
  const parts = cut(md, "##");
  const sections: Section[] = [];
  let summary = "";
  for (const part of parts.slice(1)) {
    const id = slug(part.title);
    if (/^implementation phases$/i.test(part.title)) {
      const phases = cut(part.body, "###");
      const built = phases.slice(1).map((p, index): Phase => {
        const blocks = cut(p.body, "####");
        let list = tasks(blocks.find((b) => /^tasks$/i.test(b.title))?.body ?? "");
        if (index === 3) {
          list = list.map((t, i) => (i < 4 ? t : i === 5 ? { ...t, state: "deferred", note: "to the post-MVP release" } : { ...t, state: "open" }));
        } else if (index > 3) {
          list = list.map((t) => ({ ...t, state: "open" }));
        }
        const counted = list.filter((t) => t.state !== "deferred");
        return {
          id: slug(p.title.split(":")[0] ?? p.title),
          title: p.title,
          intro: blocks[0]!.body.trim(),
          tasks: list.slice(0, 7),
          criteria: (blocks.find((b) => /^success criteria$/i.test(b.title))?.body ?? "").trim(),
          done: counted.filter((t) => t.state === "done").length,
          total: counted.length,
        };
      });
      sections.push({ id, title: part.title, component: "phases", body: "", intro: phases[0]!.body.trim(), phases: built });
    } else if (/^scope$/i.test(part.title)) {
      const sub = cut(part.body, "###");
      sections.push({
        id, title: part.title, component: "scope", body: "",
        scope: {
          inScope: sub.find((s) => /^in scope$/i.test(s.title))?.body ?? "",
          outOfScope: sub.find((s) => /^out of scope$/i.test(s.title))?.body ?? "",
        },
      });
    } else if (/^open questions$/i.test(part.title)) {
      sections.push({ id, title: part.title, component: "questions", body: "", questions: QUESTIONS });
    } else {
      if (summary === "") {
        summary = (part.body.trim().split(/\n\s*\n/)[0] ?? "").replace(/\s+/g, " ");
      }
      sections.push({ id, title: part.title, component: "text", body: part.body });
    }
  }
  return { summary, sections };
}
