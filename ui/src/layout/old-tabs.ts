import type {
  DocumentLayout,
  LayoutSection,
} from "@/api/__generated__/docz-api.schemas";

/*
 * Where an old `?tab=` link points now (IMPL-0036 Phase 5). The reader
 * used to show a document as docz-html's tabbed page, with the open tab
 * in the URL; it is one scrolling page of sections now, so a tab's name
 * becomes the hash of the first section that tab held.
 *
 * A tab was named for its regions' kind by pkg/export/html's table
 * (layout.go's tabLabels, DESIGN-0025 §4), and for its heading when the
 * kind was not in the table. TAB_OF_KIND is that table with each label
 * already made a tab name; old-tabs.test.ts holds it to the Go source.
 */
export const TAB_OF_KIND: Readonly<Record<string, string | undefined>> = {
  summary: "overview",
  overview: "overview",
  objective: "overview",
  question: "overview",
  hypothesis: "overview",
  context: "overview",
  goals: "overview",
  "non-goals": "overview",
  scope: "overview",
  when: "overview",
  prerequisites: "overview",
  "last-verified": "overview",
  problem: "problem",
  background: "background",
  proposal: "proposal",
  "detailed-design": "design",
  decision: "decision",
  consequences: "consequences",
  alternatives: "alternatives",
  risks: "risks",
  criteria: "success",
  "api-changes": "interfaces",
  "data-model": "data-model",
  phase: "phases",
  "file-changes": "changes",
  testing: "testing",
  rollout: "rollout",
  dependencies: "dependencies",
  approach: "approach",
  environment: "approach",
  findings: "findings",
  conclusion: "conclusion",
  recommendation: "conclusion",
  procedure: "procedures",
  scenario: "scenarios",
  escalation: "escalation",
  "open-questions": "open-questions",
  decisions: "decisions",
  references: "references",
};

/**
 * tabKey is a label as a tab name, as pkg/export/html's tabKey makes it:
 * lower case, each run of anything but an ASCII letter or digit one "-",
 * none at either end.
 */
export function tabKey(label: string): string {
  const key = label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
  return key === "" ? "tab" : key;
}

function tabsOf(section: LayoutSection): string[] {
  const kinds = [section.kind, ...section.regions.map((region) => region.kind)];
  const byKind = kinds.flatMap((kind) => TAB_OF_KIND[kind] ?? []);
  // A kind the table lacks was a tab named by its heading.
  return [...byKind, tabKey(section.title)];
}

/**
 * sectionForTab is the first section an old tab held: by its regions'
 * kind first, since that is what named most tabs, then by its title.
 * Undefined for a name no section answers to.
 */
export function sectionForTab(
  layout: DocumentLayout,
  tab: string,
): LayoutSection | undefined {
  const name = tab.toLowerCase();
  return (
    layout.sections.find((section) =>
      [section.kind, ...section.regions.map((region) => region.kind)].some(
        (kind) => TAB_OF_KIND[kind] === name,
      ),
    ) ?? layout.sections.find((section) => tabsOf(section).includes(name))
  );
}
