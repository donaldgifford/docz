/*
 * Writes each mockup view as one static HTML file: the rendered DOM with
 * the page's CSS and the fonts it loaded inlined, and no script but a
 * light/dark switch. Run from ui/ with the mockup's dev server up:
 *
 *   bun design/0032/snapshot.mjs http://localhost:5198
 */
import { mkdirSync, writeFileSync } from "node:fs";

import { chromium } from "@playwright/test";

const base = process.argv[2] ?? "http://localhost:5198";
const out = new URL("./snapshots/", import.meta.url).pathname;
mkdirSync(out, { recursive: true });

const VIEWS = [
  ["reader", "/donaldgifford/docz-site/impl/IMPL-0001"],
  ["export", "/mock/export"],
  ["review", "/mock/review"],
];

const SWITCH = `
document.addEventListener("click", function (e) {
  var b = e.target.closest && e.target.closest('[data-slot="mode-toggle"], button[aria-label*="mode" i], button[aria-label*="theme" i]');
  if (!b) return;
  var root = document.documentElement, dark = !root.classList.contains("dark");
  root.classList.toggle("dark", dark);
  root.setAttribute("data-mode", dark ? "dark" : "light");
});`;

const browser = await chromium.launch({ channel: "chrome" });
for (const [name, path] of VIEWS) {
  const ctx = await browser.newContext({ viewport: { width: 1500, height: 1100 }, colorScheme: "dark" });
  const page = await ctx.newPage();
  const fonts = new Map();
  page.on("response", async (res) => {
    if (/\.woff2(\?|$)/.test(res.url())) {
      try {
        fonts.set(res.url(), (await res.body()).toString("base64"));
      } catch {
        /* a font the page dropped */
      }
    }
  });
  await page.goto(base + path, { waitUntil: "networkidle" });
  await page.waitForTimeout(2500);

  const { html, css } = await page.evaluate(() => {
    let css = "";
    for (const sheet of document.styleSheets) {
      try {
        for (const rule of sheet.cssRules) css += rule.cssText + "\n";
      } catch {
        /* a sheet the page may not read */
      }
    }
    const root = document.documentElement.cloneNode(true);
    root.setAttribute("data-mode", root.classList.contains("dark") ? "dark" : "light");
    for (const el of root.querySelectorAll("script, style, link[rel=stylesheet], link[rel=modulepreload], vite-error-overlay")) el.remove();
    for (const a of root.querySelectorAll("a[href^='/']")) a.setAttribute("href", "#");
    return { html: root.outerHTML, css };
  });

  // Keep a face only when the page fetched it, and carry it in the file.
  const inlined = css.replace(/@font-face\s*{[^}]*}/g, (rule) => {
    const m = /url\("?([^")]+\.woff2[^")]*)"?\)/.exec(rule);
    if (m === null) return "";
    const data = fonts.get(new URL(m[1], base).href);
    return data === undefined ? "" : rule.replace(m[0], `url(data:font/woff2;base64,${data})`);
  });

  const file = html
    .replace("</head>", `<style>${inlined.replaceAll("</style", "<\\/style")}</style></head>`)
    .replace("</body>", `<script>${SWITCH}</script></body>`);
  writeFileSync(`${out}${name}.html`, "<!doctype html>\n" + file);
  await page.screenshot({ path: `${out}${name}.png` });
  console.log(name, Math.round(file.length / 1024) + " KB", fonts.size + " fonts");
  await ctx.close();
}
await browser.close();
