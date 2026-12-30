/// <reference types="node" />
import { readdirSync, readFileSync } from "node:fs";
import { resolve } from "node:path";

import { describe, expect, it } from "vitest";

import { railEntries } from "@/layout/place";

import type { DocumentLayout } from "@/api/__generated__/docz-api.schemas";

/*
 * The rail for a document of each built-in type, over pkg/layout's own
 * goldens: the models docz-api and `docz inspect` print for the six type
 * packages' corpora. Read from disk, as contrast.test.ts reads
 * pkg/theme, so a change to the model's cutting shows here too.
 */
const GOLDENS = resolve(process.cwd(), "../pkg/layout/testdata");
const TYPES = ["rfc", "adr", "design", "impl", "investigation", "runbook"];

function goldens(type: string): [string, DocumentLayout][] {
  const dir = resolve(GOLDENS, type);
  return readdirSync(dir)
    .filter((file) => file.endsWith(".layout.json"))
    .map((file) => [
      `${type}/${file}`,
      JSON.parse(readFileSync(resolve(dir, file), "utf8")) as DocumentLayout,
    ]);
}

describe.each(TYPES)("the rail of a %s", (type) => {
  const all = goldens(type);

  it("has goldens to read", () => {
    expect(all.length).toBeGreaterThan(0);
  });

  it.each(all)("%s: lists every section, then its H3s", (_, layout) => {
    const entries = railEntries(layout);

    // The first level is the model's sections, in order, by id and title.
    expect(
      entries
        .filter((entry) => entry.depth === 2)
        .map((entry) => [entry.id, entry.text]),
    ).toEqual(layout.sections.map((section) => [section.id, section.title]));

    // Under each, its headings one level down and nothing deeper.
    let at = 0;
    for (const section of layout.sections) {
      expect(entries[at]?.id).toBe(section.id);
      at += 1;
      for (const heading of section.headings) {
        if (heading.depth !== 3 || heading.id === section.id) {
          continue;
        }
        expect(entries[at]).toEqual({
          depth: 3,
          text: heading.text,
          id: heading.id,
        });
        at += 1;
      }
    }
    expect(at).toBe(entries.length);

    // An entry is a link target, so no two share an id.
    const ids = entries.map((entry) => entry.id);
    expect(new Set(ids).size).toBe(ids.length);
    expect(ids.every((id) => id !== "")).toBe(true);
  });

  it("matches the recorded rail for the type's first document", () => {
    const first = all[0];
    if (first === undefined) {
      throw new Error(`no golden for ${type}`);
    }
    expect(
      railEntries(first[1]).map(
        (entry) => `${"  ".repeat(entry.depth - 2)}${entry.text} #${entry.id}`,
      ),
    ).toMatchSnapshot(first[0]);
  });
});
