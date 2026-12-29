import { describe, expect, it } from "vitest";

import { sourceFiles } from "@/test/source-tree";

/*
 * One place sets HTML (IMPL-0036 Phase 7). The reader used to inject
 * docz-api's fragment; it now draws every document as React elements from
 * its own sanitized render, so the only HTML string that reaches the DOM
 * is the SVG mermaid.render returns, set in MermaidBlock. This reads the
 * source as text and fails on any other sink, in a component or in a
 * comment: a second one is a decision, and it is made by changing this
 * list and extending the XSS suites, not by writing the line.
 */

const SINKS =
  /dangerouslySetInnerHTML|\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML|document\.write|createContextualFragment|setHTMLUnsafe|srcdoc/;

/** The one file that may set HTML, and how many times. */
const ALLOWED: Readonly<Record<string, number>> = {
  "markdown/mermaid-block.tsx": 1,
};

const shipped = sourceFiles(/\.(ts|tsx)$/).filter(
  (file) => !/\.test\.tsx?$/.test(file.path) && !file.path.startsWith("test/"),
);

function sinksIn(text: string): string[] {
  return text.split("\n").filter((line) => SINKS.test(line));
}

describe("HTML sinks", () => {
  it("scans the source the site ships", () => {
    expect(shipped.length).toBeGreaterThan(100);
    for (const path of [
      "markdown/mermaid-block.tsx",
      "layout/document-view.tsx",
      "routes/doc.tsx",
      "review/app.tsx",
    ]) {
      expect(
        shipped.some((file) => file.path === path),
        path,
      ).toBe(true);
    }
  });

  it("are in MermaidBlock and nowhere else", () => {
    const found = Object.fromEntries(
      shipped
        .map((file) => [file.path, sinksIn(file.text).length] as const)
        .filter(([, count]) => count > 0),
    );
    expect(found).toEqual(ALLOWED);
  });

  it("would see one", () => {
    expect(sinksIn("<div dangerouslySetInnerHTML={inner} />")).toHaveLength(1);
    expect(sinksIn("host.innerHTML = svg;")).toHaveLength(1);
    expect(sinksIn("const html = host.innerHTML;")).toHaveLength(0);
  });
});
