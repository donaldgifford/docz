/// <reference types="node" />
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

import { describe, expect, it } from "vitest";

import { sectionForTab, TAB_OF_KIND, tabKey } from "@/layout/old-tabs";
import { DEMO_LAYOUTS } from "@/mocks/fixtures";

function demo(key: string) {
  const layout = DEMO_LAYOUTS[key];
  if (layout === undefined) {
    throw new Error(`no demo layout ${key}`);
  }
  return layout;
}

describe("TAB_OF_KIND", () => {
  it("is pkg/export/html's tab table, each label as a tab name", () => {
    const go = readFileSync(
      resolve(process.cwd(), "../pkg/export/html/layout.go"),
      "utf8",
    );
    const consts = new Map(
      [...go.matchAll(/^\t(\w+)\s*=\s*"([^"]+)"$/gm)].map((m) => [m[1], m[2]]),
    );
    const value = (token: string): string => {
      const text = token.startsWith('"')
        ? token.slice(1, -1)
        : consts.get(token);
      if (text === undefined) {
        throw new Error(`layout.go: unknown constant ${token}`);
      }
      return text;
    };
    const table = /var tabLabels = map\[string\]string\{([\s\S]*?)\n\}/.exec(
      go,
    )?.[1];
    if (table === undefined) {
      throw new Error("layout.go has no tabLabels");
    }
    const want = Object.fromEntries(
      [...table.matchAll(/^\t("[^"]+"|\w+):\s*("[^"]+"|\w+),$/gm)].map((m) => [
        value(m[1] ?? ""),
        tabKey(value(m[2] ?? "")),
      ]),
    );
    expect(Object.keys(want).length).toBeGreaterThan(30);
    expect(TAB_OF_KIND).toEqual(want);
  });
});

describe("tabKey", () => {
  it.each([
    ["Open questions", "open-questions"],
    ["Data model", "data-model"],
    ["API / Interface Changes", "api-interface-changes"],
    ["  Détails  ", "d-tails"],
    ["???", "tab"],
  ])("makes %j the tab %s", (label, key) => {
    expect(tabKey(label)).toBe(key);
  });
});

describe("sectionForTab", () => {
  it("finds the section a kind's tab held", () => {
    const impl = demo("donaldgifford/docz-site/IMPL-0001");
    expect(sectionForTab(impl, "phases")?.id).toBe("implementation-phases");
    expect(sectionForTab(impl, "overview")?.id).toBe("objective");
    const design = demo("donaldgifford/docz-api/DESIGN-0001");
    expect(sectionForTab(design, "open-questions")?.component).toBe(
      "questions",
    );
    const runbook = demo("donaldgifford/docz-site/RUNBOOK-0001");
    expect(sectionForTab(runbook, "procedures")?.component).toBe("procedures");
  });

  it("finds a tab that was named by its heading", () => {
    const design = demo("donaldgifford/docz-api/DESIGN-0001");
    const named = design.sections.find(
      (section) => TAB_OF_KIND[section.kind] === undefined,
    );
    if (named === undefined) {
      throw new Error("every demo section has a tabled kind");
    }
    expect(sectionForTab(design, tabKey(named.title))?.id).toBe(named.id);
  });

  it("folds case and answers nothing for a name no section has", () => {
    const impl = demo("donaldgifford/docz-site/IMPL-0001");
    expect(sectionForTab(impl, "Phases")?.id).toBe("implementation-phases");
    expect(sectionForTab(impl, "no-such-tab")).toBeUndefined();
    expect(sectionForTab(impl, "")).toBeUndefined();
  });
});
