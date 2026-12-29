import { describe, expect, test } from "bun:test";

import {
  injectRuntimeConfig,
  resolveAuthProviders,
  resolveLogFormat,
  resolveLogLevel,
  resolveMermaidLayout,
  resolveTheme,
  themeNotice,
  resolveNavLinks,
  runtimeConfigScript,
  type RuntimeConfig,
} from "./serve";

/** A config with everything at its default, for tests varying one field. */
function config(overrides: Partial<RuntimeConfig> = {}): RuntimeConfig {
  return {
    authProviders: ["github"],
    nav: [],
    mermaidLayout: "elk",
    theme: "paper",
    ...overrides,
  };
}

describe("resolveAuthProviders", () => {
  test("defaults to GitHub when unset or empty", () => {
    expect(resolveAuthProviders(undefined)).toEqual(["github"]);
    expect(resolveAuthProviders("")).toEqual(["github"]);
  });

  test("keeps whitelisted providers in order", () => {
    expect(resolveAuthProviders("keycloak,github")).toEqual([
      "keycloak",
      "github",
    ]);
  });

  test("normalizes case/space and dedupes", () => {
    expect(resolveAuthProviders(" Okta , OKTA ,github")).toEqual([
      "okta",
      "github",
    ]);
  });

  test("drops unknown keys and falls back to GitHub when all are unknown", () => {
    expect(resolveAuthProviders("okta,facebook")).toEqual(["okta"]);
    expect(resolveAuthProviders("facebook, google")).toEqual(["github"]);
  });
});

describe("resolveNavLinks", () => {
  test("returns [] when unset, empty, or unparseable", () => {
    expect(resolveNavLinks(undefined)).toEqual([]);
    expect(resolveNavLinks("")).toEqual([]);
    expect(resolveNavLinks("   ")).toEqual([]);
    expect(resolveNavLinks("not json")).toEqual([]);
    expect(resolveNavLinks('{"label":"x","href":"/x"}')).toEqual([]);
    expect(resolveNavLinks('"a string"')).toEqual([]);
  });

  test("keeps valid entries in order", () => {
    expect(
      resolveNavLinks(
        '[{"label":"RFCs","href":"/donaldgifford/rfcs"},' +
          '{"label":"Team Docs","href":"/donaldgifford/docs/docs"}]',
      ),
    ).toEqual([
      { label: "RFCs", href: "/donaldgifford/rfcs" },
      { label: "Team Docs", href: "/donaldgifford/docs/docs" },
    ]);
  });

  test("caps at six entries", () => {
    const many = JSON.stringify(
      Array.from({ length: 9 }, (_, i) => ({
        label: `Pin ${String(i)}`,
        href: `/pin/${String(i)}`,
      })),
    );
    expect(resolveNavLinks(many)).toHaveLength(6);
  });

  test("drops invalid entries but keeps the rest", () => {
    const mixed = JSON.stringify([
      { label: "ok", href: "/fine" },
      { label: "<img onerror=alert(1)>", href: "/x" }, // label charset
      { label: "way too long a label for the topbar row", href: "/x" },
      { label: "no href" },
      { label: "rel", href: "relative/path" }, // no leading /
      { label: "proto", href: "//evil.example" }, // protocol-relative
      { label: "abs", href: "https://evil.example" },
      { label: "js", href: "javascript:alert(1)" },
      { label: "space", href: "/has space" },
      { label: "markup", href: '/x"><script>alert(1)</script>' },
      { label: "long", href: `/${"a".repeat(200)}` }, // > 200 total
      "not an object",
      null,
      { label: "also ok", href: "/fine?tab=1#frag" },
    ]);
    expect(resolveNavLinks(mixed)).toEqual([
      { label: "ok", href: "/fine" },
      { label: "also ok", href: "/fine?tab=1#frag" },
    ]);
  });
});

describe("resolveTheme", () => {
  test("defaults to paper when unset, empty, or unknown", () => {
    expect(resolveTheme(undefined)).toBe("paper");
    expect(resolveTheme("")).toBe("paper");
    expect(resolveTheme("neon")).toBe("paper");
    expect(resolveTheme('classic"</script>')).toBe("paper");
  });

  test("keeps a theme pkg/theme has, folded", () => {
    expect(resolveTheme("classic")).toBe("classic");
    expect(resolveTheme(" Paper ")).toBe("paper");
  });

  test("says a set DOCZ_THEME has no effect, and nothing when unset", () => {
    expect(themeNotice(undefined)).toBeUndefined();
    expect(themeNotice("  ")).toBeUndefined();
    expect(themeNotice("classic")).toEqual({
      message:
        "DOCZ_THEME is set and has no effect: documents are drawn in the docz theme",
      theme: "classic",
    });
    // The value logged is the resolved name, never the variable's text.
    expect(themeNotice('neon"</script>')?.theme).toBe("paper");
  });

  test("publishes the theme in the runtime config", () => {
    expect(
      runtimeConfigScript(config({ theme: resolveTheme("classic") })),
    ).toContain('"theme":"classic"');
  });
});

describe("resolveMermaidLayout", () => {
  test("defaults to elk when unset, empty, or unknown", () => {
    expect(resolveMermaidLayout(undefined)).toBe("elk");
    expect(resolveMermaidLayout("")).toBe("elk");
    expect(resolveMermaidLayout("   ")).toBe("elk");
    expect(resolveMermaidLayout("cytoscape")).toBe("elk");
  });

  test("accepts both layouts, normalizing case and space", () => {
    expect(resolveMermaidLayout("dagre")).toBe("dagre");
    expect(resolveMermaidLayout(" ELK ")).toBe("elk");
    expect(resolveMermaidLayout("Dagre")).toBe("dagre");
  });

  test("never passes hostile text through", () => {
    // The closed set is the whole defense: anything that is not one of
    // the two names becomes the default, so no env string can reach the
    // inline <script>.
    for (const hostile of [
      "elk</script><script>alert(1)</script>",
      '"><img src=x onerror=alert(1)>',
      "elk,dagre",
      "__proto__",
    ]) {
      expect(resolveMermaidLayout(hostile)).toBe("elk");
    }
  });
});

describe("resolveLogLevel", () => {
  test("defaults to info when unset, empty, or unknown", () => {
    expect(resolveLogLevel(undefined)).toBe("info");
    expect(resolveLogLevel("")).toBe("info");
    expect(resolveLogLevel("   ")).toBe("info");
    expect(resolveLogLevel("trace")).toBe("info");
    expect(resolveLogLevel("verbose")).toBe("info");
  });

  test("accepts every level, normalizing case and space", () => {
    expect(resolveLogLevel("debug")).toBe("debug");
    expect(resolveLogLevel(" DEBUG ")).toBe("debug");
    expect(resolveLogLevel("Warn")).toBe("warn");
    expect(resolveLogLevel("error")).toBe("error");
  });

  test("an unknown level fails CLOSED — quieter, never noisier", () => {
    // A typo'd level must not silently turn on debug output on a
    // production deployment, where debug carries request paths.
    expect(resolveLogLevel("dbug")).toBe("info");
    expect(resolveLogLevel("__proto__")).toBe("info");
  });
});

describe("resolveLogFormat", () => {
  test("defaults to json when unset, empty, or unknown", () => {
    expect(resolveLogFormat(undefined)).toBe("json");
    expect(resolveLogFormat("")).toBe("json");
    expect(resolveLogFormat("logfmt")).toBe("json");
  });

  test("accepts both formats, normalizing case and space", () => {
    expect(resolveLogFormat("text")).toBe("text");
    expect(resolveLogFormat(" TEXT ")).toBe("text");
    expect(resolveLogFormat("json")).toBe("json");
  });
});

describe("runtimeConfigScript / injectRuntimeConfig", () => {
  test("emits a script that publishes the validated provider list", () => {
    const script = runtimeConfigScript(
      config({ authProviders: ["keycloak", "github"] }),
    );
    expect(script).toBe(
      '<script>window.__DOCZ_CONFIG__={"authProviders":["keycloak","github"],' +
        '"nav":[],"mermaidLayout":"elk","theme":"paper"};</script>',
    );
  });

  test("publishes the chosen diagram layout", () => {
    expect(
      runtimeConfigScript(
        config({ mermaidLayout: resolveMermaidLayout("dagre") }),
      ),
    ).toContain('"mermaidLayout":"dagre"');
    expect(
      runtimeConfigScript(
        config({ mermaidLayout: resolveMermaidLayout("nonsense") }),
      ),
    ).toContain('"mermaidLayout":"elk"');
  });

  test("closed whitelist means no HTML/JS breakout is possible", () => {
    // Whatever the env, the script body only ever contains whitelist keys.
    const script = runtimeConfigScript(
      config({
        authProviders: resolveAuthProviders("okta</script>"),
        mermaidLayout: resolveMermaidLayout("elk</script>"),
      }),
    );
    expect(script).not.toContain("</script></script>");
    expect(script).toContain('{"authProviders":["github"]');
    expect(script).toContain('"mermaidLayout":"elk"');
  });

  test("injects the config ahead of the entry bundle (Vite head-script)", () => {
    // Vite emits the entry <script type="module"> inside <head>.
    const html =
      '<!doctype html><html><head><meta charset="UTF-8" />' +
      '<script type="module" crossorigin src="/assets/index.js"></script>' +
      '</head><body><div id="root"></div></body></html>';
    const out = injectRuntimeConfig(
      html,
      runtimeConfigScript(config({ authProviders: ["okta"] })),
    );
    expect(out).toContain("__DOCZ_CONFIG__");
    // Textually before the entry bundle — not relying on module defer.
    expect(out.indexOf("__DOCZ_CONFIG__")).toBeLessThan(
      out.indexOf("/assets/index.js"),
    );
    // Inside <head>, and charset stays first.
    expect(out.indexOf("__DOCZ_CONFIG__")).toBeLessThan(out.indexOf("</head>"));
    expect(out.indexOf("charset")).toBeLessThan(out.indexOf("__DOCZ_CONFIG__"));
  });

  test("falls back to prepending when there is no <head>", () => {
    const out = injectRuntimeConfig("<body>x</body>", "<script>y</script>");
    expect(out.startsWith("<script>y</script>")).toBe(true);
  });

  test("hostile DOCZ_NAV_LINKS can never break out of the script", () => {
    // Everything markup-shaped dies in validation…
    const hostile = JSON.stringify([
      { label: "x", href: "/x</script><script>alert(1)</script>" },
      { label: "</script>", href: "/y" },
    ]);
    const script = runtimeConfigScript(
      config({ nav: resolveNavLinks(hostile) }),
    );
    expect(script).toBe(
      '<script>window.__DOCZ_CONFIG__={"authProviders":["github"],' +
        '"nav":[],"mermaidLayout":"elk","theme":"paper"};</script>',
    );
    // …and even a value that somehow carried "</" is escaped so the
    // parser can't see a terminator mid-string.
    const belt = runtimeConfigScript(
      config({ nav: [{ label: "x", href: "/x</script>" }] }),
    );
    expect(belt).not.toContain('href":"/x</script>');
    expect(belt).toContain("<\\/script>");
  });
});
