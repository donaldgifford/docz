import { afterEach, describe, expect, it, vi } from "vitest";

import { defaultTheme, parseTheme } from "@/lib/theme";

afterEach(() => {
  delete window.__DOCZ_CONFIG__;
  vi.unstubAllEnvs();
});

describe("parseTheme", () => {
  it("accepts a theme pkg/theme has, folded", () => {
    expect(parseTheme("paper")).toBe("paper");
    expect(parseTheme(" Classic ")).toBe("classic");
  });

  it("refuses anything else", () => {
    expect(parseTheme("neon")).toBeUndefined();
    expect(parseTheme('paper"><script>')).toBeUndefined();
    expect(parseTheme(7)).toBeUndefined();
    expect(parseTheme(undefined)).toBeUndefined();
  });
});

describe("defaultTheme", () => {
  it("is docz with nothing configured", () => {
    expect(defaultTheme()).toBe("docz");
  });

  it("is docz whatever the deployment or the build set", () => {
    vi.stubEnv("VITE_THEME", "paper");
    window.__DOCZ_CONFIG__ = { theme: "classic" };
    expect(defaultTheme()).toBe("docz");
    window.__DOCZ_CONFIG__ = { theme: "neon" };
    expect(defaultTheme()).toBe("docz");
  });
});
