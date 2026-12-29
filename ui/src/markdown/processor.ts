import rehypeShikiFromHighlighter from "@shikijs/rehype/core";
import { toString as hastToString } from "hast-util-to-string";
import { toJsxRuntime } from "hast-util-to-jsx-runtime";
import type { ReactNode } from "react";
import { Fragment, jsx, jsxs } from "react/jsx-runtime";
import rehypeRaw from "rehype-raw";
import rehypeSanitize from "rehype-sanitize";
import rehypeSlug from "rehype-slug";
import remarkGfm from "remark-gfm";
import remarkParse from "remark-parse";
import remarkRehype from "remark-rehype";
import {
  createHighlighterCore,
  type HighlighterCore,
  type ShikiTransformer,
} from "shiki/core";
import { createJavaScriptRegexEngine } from "shiki/engine/javascript";
import { unified } from "unified";
import { visit } from "unist-util-visit";

import type { Region } from "@/cli/__generated__/inspect";

import { remarkCaptureCodeMeta } from "@/markdown/capture-code-meta";
import { remarkGithubAlerts } from "@/markdown/github-alerts";
import { MarkdownAnchor } from "@/markdown/markdown-anchor";
import {
  MarkdownH2,
  MarkdownH3,
  MarkdownH4,
} from "@/markdown/markdown-heading";
import { MarkdownInput } from "@/markdown/markdown-input";
import { MarkdownPre } from "@/markdown/markdown-pre";
import { preprocessDoczMarkdown } from "@/markdown/preprocess";
import { preLineCarrier, rehypeDataLine } from "@/markdown/rehype-data-line";
import { rehypeMermaidMarker } from "@/markdown/mermaid-marker";
import { rehypeWidgetMarker } from "@/markdown/widget-marker";
import {
  resolveRelativeLinks,
  type RelativeLinkContext,
} from "@/markdown/relative-links";
import { sanitizeSchema } from "@/markdown/schema";
import { rehypeRegions } from "@/review/regions";
import { CODE_BG, liftThemeContrast } from "@/markdown/theme-contrast";
import { rehypeWrapCodeblocks } from "@/markdown/wrap-codeblock";
import { rehypeWrapTables } from "@/markdown/wrap-table";
import { linkifyDocIds, type XrefResolver } from "@/markdown/xrefs";

import type { Element, ElementContent, Root, RootContent } from "hast";

export interface TocEntry {
  depth: 2 | 3 | 4;
  text: string;
  id: string;
}

/** One top-level node of a rendered document, with where it starts. */
export interface RenderedBlock {
  /** The node's first line in the source, 1-based. */
  line: number;
  node: ReactNode;
}

export interface RenderedMarkdown {
  content: ReactNode;
  toc: TocEntry[];
  /**
   * With `lines`: the document's top-level nodes in order, each with its
   * start line, which is how a layout model's sections claim them
   * (DESIGN-0032 §4). `content` is the same nodes in one tree.
   */
  blocks?: RenderedBlock[];
}

/*
 * Pipeline order is a security invariant (DESIGN-0001 Decision 6):
 * rehype-raw must parse embedded HTML BEFORE rehype-sanitize so the
 * sanitizer sees real nodes, and Shiki must run AFTER sanitize so its
 * (trusted, generated) styling survives. Never reorder; never render
 * markdown outside this module.
 */

// Slim grammar set per the design; each import is its own lazy chunk.
// The pure-JS regex engine avoids shipping the oniguruma wasm.
let highlighterPromise: Promise<HighlighterCore> | undefined;

function getHighlighter(): Promise<HighlighterCore> {
  highlighterPromise ??= createHighlighterCore({
    // One theme per mode (DESIGN-0028 §9), each with every token
    // color that fails AA on its mode's code surface lifted, once —
    // see theme-contrast.ts.
    themes: [
      import("shiki/themes/github-light.mjs").then((mod) =>
        liftThemeContrast(mod.default, CODE_BG.light),
      ),
      import("shiki/themes/github-dark.mjs").then((mod) =>
        liftThemeContrast(mod.default, CODE_BG.dark),
      ),
    ],
    langs: [
      import("shiki/langs/yaml.mjs"),
      import("shiki/langs/go.mjs"),
      import("shiki/langs/typescript.mjs"),
      import("shiki/langs/javascript.mjs"),
      import("shiki/langs/bash.mjs"),
      import("shiki/langs/json.mjs"),
      import("shiki/langs/hcl.mjs"),
      import("shiki/langs/sql.mjs"),
      import("shiki/langs/python.mjs"),
    ],
    engine: createJavaScriptRegexEngine(),
  });
  return highlighterPromise;
}

// remark-rehype already emits footnote ids with the `user-content-`
// prefix; the sanitizer's clobber step then prefixes every id again,
// so trusted footnote anchors end up `user-content-user-content-*`
// while their hrefs keep a single prefix. Collapsing the repeat
// restores the round trip without weakening clobbering — user-authored
// ids are never pre-prefixed, so they can't hit this path.
function rehypeCollapseDoubleClobber() {
  return (tree: Root): void => {
    visit(tree, "element", (node) => {
      const id = node.properties.id;
      if (
        typeof id === "string" &&
        id.startsWith("user-content-user-content-")
      ) {
        node.properties.id = id.replace(/^(?:user-content-)+/, "user-content-");
      }
    });
  };
}

// Stamps the codeblock-chrome hooks onto the emitted <pre>:
// data-language feeds the header badge and MarkdownPre's region label,
// data-caption the header's filename slot. Both land post-sanitize
// from pipeline-generated values — schema.ts strips the same
// attributes out of document HTML, and the caption string was already
// charset-validated by the schema's metastring pattern.
const codeblockChromeTransformer: ShikiTransformer = {
  name: "docz:codeblock-chrome",
  pre(node) {
    // this.options.lang is post-fallback: a fence outside the slim
    // grammar set reads "text" here and stays bare (nothing useful
    // to badge when we can't highlight it either).
    const lang = this.options.lang;
    if (lang !== "" && lang !== "text" && lang !== "plain" && lang !== "txt") {
      node.properties.dataLanguage = lang;
    }
    const caption = this.options.meta?.__raw;
    if (typeof caption === "string" && caption.length > 0) {
      node.properties.dataCaption = caption;
    }
  },
};

const TOC_TAGS: Readonly<Record<string, 2 | 3 | 4 | undefined>> = {
  h2: 2,
  h3: 3,
  h4: 4,
};

function rehypeCollectToc(toc: TocEntry[]) {
  return (tree: Root): void => {
    visit(tree, "element", (node) => {
      const depth = TOC_TAGS[node.tagName];
      const id = node.properties.id;
      if (depth !== undefined && typeof id === "string") {
        toc.push({ depth, text: hastToString(node), id });
      }
    });
  };
}

export interface RenderOptions {
  /** Sibling doc-id resolver; tokens that resolve become router links. */
  xrefs?: XrefResolver;
  /** Relative-href resolution: the source's own repo path + path map. */
  links?: RelativeLinkContext;
  /**
   * docz-review's render mode (DESIGN-0024 section 5): `raw` is the whole
   * document as written, frontmatter and ToC included. Both are blanked
   * rather than cut, and every block carries a `data-line` equal to its
   * line in `raw`, stamped after sanitize so a document cannot forge it.
   */
  review?: boolean;
  /**
   * Review mode only: `docz inspect`'s regions, each wrapped as a
   * `<section data-region data-ordinal>` around the blocks it holds.
   */
  regions?: readonly Region[];
  /**
   * Stamp `data-line` on every block, as the review mode does, and
   * return the top-level nodes with their start lines (IMPL-0036 Phase
   * 5). The caller blanks what it cuts (`preserveLines`), so a line here
   * is a line of the document; nothing is preprocessed for it, and
   * regions are not wrapped.
   */
  lines?: boolean;
  /**
   * Heading ids by source line, from a layout model's `headings[]`
   * (IMPL-0036 Phase 5). A heading on one of these lines takes the
   * model's id in place of rehype-slug's, so the rail, a link copied
   * from an exported page, and the heading agree on one id. The ids are
   * docz-api's slugs, never document text; a heading the model does not
   * list keeps its slug, moved aside if the model uses it.
   */
  headingIds?: ReadonlyMap<number, string>;
}

const HEADING_TAG = /^h[1-6]$/;

function rehypeModelHeadingIds(ids: ReadonlyMap<number, string>) {
  return (tree: Root): void => {
    const used = new Set(ids.values());
    const unlisted: Element[] = [];
    visit(tree, "element", (node) => {
      if (!HEADING_TAG.test(node.tagName)) {
        return;
      }
      const line = node.position?.start.line;
      const id = line === undefined ? undefined : ids.get(line);
      if (id === undefined) {
        unlisted.push(node);
      } else {
        node.properties.id = id;
      }
    });
    // What is left keeps its slug unless the model, or an earlier one of
    // these, has it: then it takes the first free numbered form.
    for (const node of unlisted) {
      const own = node.properties.id;
      if (typeof own !== "string") {
        continue;
      }
      let id = own;
      for (let n = 1; used.has(id); n += 1) {
        id = `${own}-${String(n)}`;
      }
      node.properties.id = id;
      used.add(id);
    }
  };
}

function dataLineOf(node: ElementContent | RootContent): number | undefined {
  if (node.type !== "element") {
    return undefined;
  }
  const own = Number(node.properties.dataLine);
  if (Number.isInteger(own) && own > 0) {
    return own;
  }
  // A wrapper the pipeline added (a code block's chrome, a table's
  // scroller) has no position: its line is its first stamped child's.
  for (const child of node.children) {
    const line = dataLineOf(child);
    if (line !== undefined) {
      return line;
    }
  }
  return undefined;
}

/**
 * topLevelBlocks splits the tree at its top level. Shiki leaves each
 * block it highlighted inside a root of its own, so a nested root is
 * read through. A node with no line (one the pipeline made) takes the
 * line of the one before it, so it stays with the section that one is
 * in.
 */
function topLevelBlocks(tree: Root): { line: number; node: RootContent }[] {
  const blocks: { line: number; node: RootContent }[] = [];
  let last = 1;
  const walk = (children: readonly (RootContent | Root)[]): void => {
    for (const node of children) {
      if (node.type === "root") {
        walk(node.children);
        continue;
      }
      if (node.type !== "element") {
        continue;
      }
      last = dataLineOf(node) ?? last;
      blocks.push({ line: last, node });
    }
  };
  walk(tree.children);
  return blocks;
}

export async function renderMarkdown(
  raw: string,
  options?: RenderOptions,
): Promise<RenderedMarkdown> {
  const toc: TocEntry[] = [];
  const highlighter = await getHighlighter();
  const review = options?.review === true;
  const stamped = review || options?.lines === true;
  const regions = options?.regions;
  const source = review
    ? preprocessDoczMarkdown(raw, { preserveLines: true })
    : raw;
  // Shiki drops the <pre> stamp; the carrier puts it back.
  const carrier = preLineCarrier();

  const processor = unified()
    .use(remarkParse)
    .use(remarkGfm)
    .use(remarkGithubAlerts)
    .use(remarkCaptureCodeMeta)
    .use(remarkRehype, { allowDangerousHtml: true })
    .use(rehypeRaw)
    .use(rehypeSanitize, sanitizeSchema)
    .use(rehypeCollapseDoubleClobber)
    // Post-sanitize, so the stamp is the only data-line on the page.
    .use(() => (stamped ? rehypeDataLine() : undefined))
    .use(() =>
      review && regions !== undefined ? rehypeRegions(regions) : undefined,
    )
    .use(rehypeSlug)
    .use(() =>
      options?.headingIds === undefined
        ? undefined
        : rehypeModelHeadingIds(options.headingIds),
    )
    .use(() => rehypeCollectToc(toc))
    // Before Shiki: strips language-mermaid so the highlighter never
    // replaces (and unmarks) the pre.
    .use(() => rehypeMermaidMarker())
    // Beside it, for the same reason: the docz-* widget fences.
    .use(() => rehypeWidgetMarker())
    .use(() => (stamped ? carrier.collect() : undefined))
    .use(() =>
      // HighlighterCore is HighlighterGeneric<never, never>; the plugin
      // asks for <any, any>. Same object, incompatible variance — adapt
      // through the plugin's own parameter type.
      rehypeShikiFromHighlighter(
        highlighter as Parameters<typeof rehypeShikiFromHighlighter>[0],
        {
          // Both sets go on every token as --shiki-light and
          // --shiki-dark, with no color of its own; tokens.css picks
          // one from the `dark` class, so a mode change repaints code
          // with no re-render.
          themes: { light: "github-light", dark: "github-dark" },
          defaultColor: false,
          // Languages outside the slim set fall back to plain text.
          fallbackLanguage: "text",
          transformers: [codeblockChromeTransformer],
        },
      ),
    )
    .use(() => (stamped ? carrier.restore() : undefined))
    .use(() => rehypeWrapCodeblocks())
    // Wide tables scroll inside div.table-wrap instead of widening.
    .use(() => rehypeWrapTables());

  /* eslint-disable @typescript-eslint/no-unsafe-assignment --
     typescript-eslint's checker computes an error type in this
     unified/hast chain (the flagged statement shifts as imports change)
     while tsc and the raw TS compiler API both report zero diagnostics
     for the file (verified against TS 5.9.3). The explicit annotations
     keep every downstream use fully typed. */
  const hast: Root = await processor.run(processor.parse(source));
  // Both run after sanitize (structure is trusted); emitted hrefs come
  // from API data, never document text.
  if (options?.xrefs !== undefined) {
    linkifyDocIds(hast, options.xrefs);
  }
  if (options?.links !== undefined) {
    resolveRelativeLinks(hast, options.links);
  }
  const toJsx = (tree: Root): ReactNode => {
    const node: ReactNode = toJsxRuntime(tree, {
      Fragment,
      jsx,
      jsxs,
      components: {
        a: MarkdownAnchor,
        pre: MarkdownPre,
        // Task-list checkboxes get an accessible name (a11y "label" rule).
        input: MarkdownInput,
        // ToC-collected headings get the copy-link affordance.
        h2: MarkdownH2,
        h3: MarkdownH3,
        h4: MarkdownH4,
      },
    });
    return node;
  };
  /* eslint-enable @typescript-eslint/no-unsafe-assignment */
  const content = toJsx(hast);
  if (options?.lines !== true) {
    return { content, toc };
  }
  const blocks: RenderedBlock[] = topLevelBlocks(hast).map(
    ({ line, node }) => ({
      line,
      node: toJsx({ type: "root", children: [node] }),
    }),
  );
  return { content, toc, blocks };
}
