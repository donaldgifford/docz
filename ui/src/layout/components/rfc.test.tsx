import { describe, expect, it } from "vitest";

import { mountCorpus, mountSection, sectionOf } from "@/test/layout-corpus";

/* An RFC's components over pkg/layout's goldens. */
describe("risks", () => {
  it.each(["rfc/grammar", "rfc/booty-rfc-0001"])(
    "%s: counts the table's rows above the table it keeps",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "risks");
      const model = layout.sections.find((s) => s.component === "risks");
      const tables = model?.facts?.risks?.tables ?? [];
      expect(
        [...section.querySelectorAll("[data-risks]")].map((el) =>
          Number(el.getAttribute("data-risks")),
        ),
      ).toEqual(tables.map((table) => table.rows));
      // The table is the pipeline's, with as many body rows as counted.
      const table = section.querySelector("table");
      expect(table).toHaveAttribute("data-line", String(tables[0]?.line));
      expect(table?.querySelectorAll("tbody tr")).toHaveLength(
        tables[0]?.rows ?? -1,
      );
    },
  );

  it("is text with no table", async () => {
    const { container } = await mountSection("## Risks\n\nNone yet.", {
      component: "risks",
      facts: { risks: { tables: [] } },
    });
    expect(
      container.querySelector('section[data-component="text"]'),
    ).toHaveTextContent("None yet.");
  });
});

describe("criteria", () => {
  it.each(["rfc/grammar", "rfc/booty-rfc-0002"])(
    "%s: draws each criterion as a row",
    async (name) => {
      const { container, layout } = await mountCorpus(name);
      const section = sectionOf(container, "criteria");
      const model = layout.sections.find((s) => s.component === "criteria");
      const criteria = model?.facts?.criteria?.criteria ?? [];
      const rows = [...section.querySelectorAll("[data-criterion]")];
      const top = criteria.filter((c) =>
        rows.some((row) => row.getAttribute("data-line") === String(c.line)),
      );
      expect(rows.length).toBeGreaterThan(0);
      expect(rows).toHaveLength(top.length);
      expect(rows.map((row) => row.hasAttribute("data-executable"))).toEqual(
        top.map((c) => c.executable),
      );
      // Every criterion's line is on the page, in a row or under one.
      for (const criterion of criteria) {
        expect(
          section.querySelector(`[data-line="${String(criterion.line)}"]`),
        ).not.toBeNull();
      }
    },
  );

  it("marks a criterion that names a command", async () => {
    const { container } = await mountCorpus("rfc/grammar");
    const section = sectionOf(container, "criteria");
    expect(section.querySelector("[data-executable]")).toHaveTextContent(
      "has a command",
    );
  });
});
