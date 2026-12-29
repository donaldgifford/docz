import { THEMES, type ThemeName } from "@/theme/__generated__/themes";

/*
 * The theme docz-site shows documents in (DESIGN-0032 §3, IMPL-0036
 * question 3). The shell has one look, the design system's, and every
 * document surface sits inside .docz-page in the docz theme, which is
 * that look under pkg/theme's token names: a document and the frame
 * around it are one set of colours, in both modes.
 *
 * The deployment no longer picks. DOCZ_THEME is still read and checked
 * by server/serve.ts, which says so once in its log, and the value it
 * injects is ignored here. The review page never imports this module:
 * its theme is the repository's.
 */

/** The one theme the site draws a document in. */
export const SITE_THEME: ThemeName = "docz";

/** Narrow an arbitrary value to a theme pkg/theme has. */
export function parseTheme(value: unknown): ThemeName | undefined {
  if (typeof value !== "string") {
    return undefined;
  }
  const normalized = value.trim().toLowerCase();
  return THEMES.find((theme) => theme === normalized);
}

/** The document theme: docz, whatever the deployment set. */
export function defaultTheme(): ThemeName {
  return SITE_THEME;
}
