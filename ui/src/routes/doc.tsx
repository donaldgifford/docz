import { Fragment, useEffect, useMemo, useState } from "react";
import {
  Navigate,
  useLocation,
  useParams,
  useSearchParams,
} from "react-router";

import {
  useGetDoc,
  useGetDocLayout,
  useGetRepo,
} from "@/api/__generated__/docz-api";
import { NotFoundError, SessionRequiredError } from "@/api/fetcher";
import { StatusPill } from "@/components/badges";
import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";

import { DocDetails } from "@/components/doc-meta-table";
import { LifecycleRail, TocList, type DocFormat } from "@/components/doc-rail";
import {
  ErrorPanel,
  NotFoundPanel,
  SessionRequiredRedirect,
  Skeleton,
} from "@/components/query-states";
import { RepoFrame } from "@/components/repo-frame";
import { DocSurface } from "@/components/doc-surface";
import { useRepoDocIndex } from "@/hooks/useRepoDocIndex";
import { DocumentView } from "@/layout/document-view";
import { sectionForTab } from "@/layout/old-tabs";
import { headingIds, railEntries, splitSummary } from "@/layout/place";
import { useScrollToHash } from "@/layout/use-scroll-to-hash";
import { typeColor } from "@/lib/colors";
import { recordRecentDoc } from "@/lib/recentDocs";
import { useRenderedMarkdown } from "@/markdown/useRenderedMarkdown";

import type {
  Document,
  LayoutHeader,
} from "@/api/__generated__/docz-api.schemas";
import type { RenderedBlock } from "@/markdown/processor";

function ArticleSkeleton() {
  return (
    <div
      aria-hidden
      data-testid="doc-skeleton"
      className="mx-auto max-w-3xl px-6 py-10"
    >
      <Skeleton className="h-3 w-40" />
      <Skeleton className="mt-6 h-8 w-4/5" />
      <Skeleton className="mt-3 h-3 w-56" />
      <div className="mt-10 space-y-3">
        {Array.from({ length: 8 }, (_, i) => (
          <Skeleton
            key={i}
            className="h-3"
            style={{ width: `${String(100 - (i % 4) * 9)}%` }}
          />
        ))}
      </div>
    </div>
  );
}

const MD_FILENAME = /\.md$/i;

/**
 * Filename-URL repair (DESIGN-0002 Component 2, from INV-0004): a URL
 * whose `:docId` is a markdown filename — pasted from GitHub, or from
 * a doc rendered before relative-link resolution existed — redirects
 * to the canonical route when exactly one doc's `path` basename
 * matches, fragment preserved. Zero or several matches keep the
 * honest not-found panel.
 */
function FilenameFallback({
  owner,
  repo,
  type,
  docId,
}: {
  owner: string;
  repo: string;
  type: string;
  docId: string;
}) {
  const docIndex = useRepoDocIndex(owner, repo);
  const repoQuery = useGetRepo(owner, repo);
  const { hash } = useLocation();

  if (docIndex === undefined) {
    // The index needs getRepo + listDocs; a repo that itself fails can
    // never produce one, so don't hold the skeleton for it.
    if (repoQuery.isError) {
      return <NotFoundPanel />;
    }
    const repoId = `${owner}/${repo}`;
    return (
      <RepoFrame
        crumbs={[
          { label: repoId, to: `/${repoId}` },
          { label: type, to: `/${repoId}/${type}` },
          { label: docId },
        ]}
      >
        <ArticleSkeleton />
      </RepoFrame>
    );
  }

  const matches = [...docIndex.byPath.entries()].filter(
    ([path]) => path.split("/").at(-1) === docId,
  );
  const only = matches.length === 1 ? matches[0] : undefined;
  if (only === undefined) {
    return <NotFoundPanel />;
  }
  return <Navigate to={only[1] + hash} replace />;
}

/** "DESIGN-0009" → ["DESIGN", "0009"]; null when there's no separator. */
function docIdParts(docId: string): [string, string] | null {
  const idx = docId.lastIndexOf("-");
  if (idx <= 0 || idx === docId.length - 1) {
    return null;
  }
  return [docId.slice(0, idx).toUpperCase(), docId.slice(idx + 1)];
}

/**
 * The document's one header (DESIGN-0032 §4): the id line, the title,
 * the summary, and the status, author, and created row. With a layout
 * model every value is the model's, and the summary is the document's
 * lead paragraph, lifted out of the body by its lines. Without one the
 * values are the document's own and there is no summary: the lead
 * paragraph stays where it was written.
 */
function DocHeader({
  doc,
  header,
  summary = [],
}: {
  doc: Document;
  header?: LayoutHeader;
  summary?: readonly RenderedBlock[];
}) {
  const id = header?.id ?? doc.doc_id;
  const status = header?.status ?? doc.status;
  const author = header?.author ?? doc.author;
  const created = header?.created ?? doc.created;
  const parts = docIdParts(id);

  return (
    <header className="mb-6">
      {/* Id line: DESIGN / 0009, with the fading rule from the mockup */}
      <div className="mb-4 flex items-center gap-3 font-mono text-[14px] tracking-[0.04em] text-primary after:h-px after:flex-1 after:bg-gradient-to-r after:from-primary/40 after:to-transparent after:content-['']">
        <span>{parts ? `${parts[0]} / ${parts[1]}` : id}</span>
      </div>

      <h1 className="font-serif text-[clamp(1.9rem,4.5vw,2.6rem)] leading-[1.14] font-bold text-foreground">
        {header?.title ?? doc.title}
      </h1>

      {summary.length > 0 && (
        <div
          data-testid="doc-summary"
          className="mt-4 max-w-[66ch] font-serif text-[19px] leading-[1.6] text-muted-foreground [&_a]:text-primary [&_a]:underline [&_a]:underline-offset-3 [&_code]:font-mono [&_code]:text-[0.88em]"
        >
          {summary.map((block) => (
            <Fragment key={block.line}>{block.node}</Fragment>
          ))}
        </div>
      )}

      <div className="mt-4 flex flex-wrap items-center gap-[14px] font-mono text-[13px] text-muted-foreground">
        {status !== "" && (
          <>
            <StatusPill status={status} />
            <span className="text-muted-foreground">·</span>
          </>
        )}
        <span>{author === "" ? "unassigned" : author}</span>
        {created !== "" && (
          <>
            <span className="text-muted-foreground">·</span>
            <span>created {created}</span>
          </>
        )}
        {doc.confluence_url !== "" && (
          <>
            <span className="text-muted-foreground">·</span>
            <a
              href={doc.confluence_url}
              target="_blank"
              rel="noopener noreferrer"
              className="text-primary hover:underline"
            >
              View in Confluence
            </a>
          </>
        )}
      </div>
    </header>
  );
}

export function Component() {
  const { owner, repo, type, docId } = useParams();
  if (
    owner === undefined ||
    repo === undefined ||
    type === undefined ||
    docId === undefined
  ) {
    // The route pattern guarantees these; reaching here is a router bug.
    throw new Error("doc route rendered without its path params");
  }

  const docQuery = useGetDoc(owner, repo, type, docId);
  const doc = docQuery.data?.status === 200 ? docQuery.data.data : undefined;

  // The document's layout model (DESIGN-0032 §4), fetched beside the
  // document: which lines each section holds and which component draws
  // it. A failure of any kind, an older API without the route included,
  // leaves the flat render below: the document as one piece of markdown
  // with the rail of its own headings, and nothing said about it, since
  // the reader has the whole document either way.
  const layoutQuery = useGetDocLayout(owner, repo, type, docId, {
    query: { retry: false },
  });
  const layout =
    layoutQuery.data?.status === 200 ? layoutQuery.data.data : undefined;
  const layoutSettled = layoutQuery.isSuccess || layoutQuery.isError;

  // Sibling doc ids resolve to router links inside the body; the doc's
  // own id is excluded (a self-link reads oddly). Until the index
  // loads, the body renders unlinked and is linkified once, cached.
  // With a model the render also returns its top-level nodes by line,
  // and every heading takes the model's id.
  const docIndex = useRepoDocIndex(owner, repo);
  const renderOptions = useMemo(() => {
    const model =
      layout === undefined
        ? {}
        : { lines: true, headingIds: headingIds(layout) };
    if (docIndex === undefined || doc === undefined) {
      return model;
    }
    const withoutSelf = new Map(docIndex.byId);
    withoutSelf.delete(doc.doc_id.toUpperCase());
    return { ...model, xrefs: withoutSelf, paths: docIndex.byPath };
  }, [docIndex, doc, layout]);

  // One render, once it is known whether there is a model to render for.
  const rendered = useRenderedMarkdown(
    layoutSettled ? doc : undefined,
    renderOptions,
  );
  const rail = useMemo(
    () => (layout === undefined ? undefined : railEntries(layout)),
    [layout],
  );
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const oldTab = searchParams.get("tab");
  // A link to a heading lands on it once the document is drawn, which
  // for an old ?tab= link is after its redirect has named the heading.
  useScrollToHash(rendered.data !== undefined && oldTab === null);
  const [format, setFormat] = useState<DocFormat>("html");

  // Successful loads feed the palette's empty-query "recent" group.
  useEffect(() => {
    if (doc !== undefined) {
      recordRecentDoc({
        kind: "doc",
        repo: doc.repo,
        type: doc.type,
        docId: doc.doc_id,
        title: doc.title,
      });
    }
  }, [doc]);

  if (docQuery.error instanceof SessionRequiredError) {
    return <SessionRequiredRedirect />;
  }
  if (docQuery.error instanceof NotFoundError) {
    if (MD_FILENAME.test(docId)) {
      return (
        <FilenameFallback owner={owner} repo={repo} type={type} docId={docId} />
      );
    }
    return <NotFoundPanel />;
  }
  if (docQuery.isError || rendered.isError) {
    const error = docQuery.error ?? rendered.error;
    return (
      <ErrorPanel
        error={error}
        onRetry={() => {
          void (docQuery.isError ? docQuery.refetch() : rendered.refetch());
        }}
      />
    );
  }
  const repoId = `${owner}/${repo}`;

  // An old link to one of the tabbed page's tabs: the tab's first
  // section, by hash, once the model says which that is. With no model,
  // or a name no section answers to, the parameter is dropped.
  if (oldTab !== null && layoutSettled) {
    const rest = new URLSearchParams(searchParams);
    rest.delete("tab");
    const target =
      layout === undefined ? undefined : sectionForTab(layout, oldTab);
    return (
      <Navigate
        replace
        to={{
          pathname: location.pathname,
          search: rest.toString(),
          hash: target === undefined ? location.hash : `#${target.id}`,
        }}
      />
    );
  }

  // Reader inside the repository's frame: the article, with its outline
  // to the right; the repository's navigation is the shell's sidebar.
  // While the doc loads, crumbs fall back to the (possibly aliased)
  // route params.
  if (doc === undefined || rendered.data === undefined) {
    return (
      <RepoFrame
        crumbs={[
          { label: repoId, to: `/${repoId}` },
          { label: type, to: `/${repoId}/${type}` },
          { label: docId },
        ]}
      >
        <ArticleSkeleton />
      </RepoFrame>
    );
  }

  const fileName = doc.path.split("/").at(-1) ?? doc.path;
  const blocks = rendered.data.blocks;
  // With a model the lead paragraph is the header's, not the body's.
  const split =
    layout === undefined || blocks === undefined
      ? undefined
      : splitSummary(layout, blocks);
  // The model's sections when there is one, the render's headings when
  // there is not.
  const toc = rail ?? rendered.data.toc;

  return (
    <RepoFrame
      crumbs={[
        { label: repoId, to: `/${repoId}` },
        { label: doc.type, to: `/${repoId}/${doc.type}` },
        { label: fileName },
      ]}
      rail={<TocList toc={toc} />}
    >
      <DocHeader
        doc={doc}
        header={split === undefined ? undefined : layout?.header}
        summary={split?.summary}
      />

      {/* Two closed disclosures under the header (DESIGN-0032 question 7). */}
      <div className="mb-8 grid items-start gap-2 border-b border-border pb-8 sm:grid-cols-2 [&>*]:mb-0">
        <LifecycleRail
          owner={owner}
          name={repo}
          typeName={doc.type}
          currentStatus={layout?.header.status ?? doc.status}
        />
        <DocDetails doc={doc} format={format} onFormatChange={setFormat} />
      </div>

      {/* Narrow viewports: ToC as a disclosure above the article
          (the right rail hides below the frame's 1181px breakpoint). */}
      <Disclosure
        className="mb-6 min-[1181px]:hidden"
        label="On this page"
        value={`${String(toc.filter((entry) => entry.depth === 2).length)} sections`}
      >
        <TocList toc={toc} label="Sections" />
      </Disclosure>

      {format === "html" ? (
        <DocSurface accent={typeColor(doc.type)}>
          {layout !== undefined && split !== undefined ? (
            <DocumentView layout={layout} blocks={split.body} />
          ) : (
            <article className="doc-prose">{rendered.data.content}</article>
          )}
        </DocSurface>
      ) : (
        /* eslint-disable jsx-a11y/no-noninteractive-tabindex --
           scrollable region must be keyboard-reachable (see MarkdownPre) */
        <pre
          role="region"
          aria-label="raw markdown"
          tabIndex={0}
          className="overflow-x-auto border border-border bg-code-bg p-5 font-mono text-[13.5px] leading-[1.55] whitespace-pre-wrap text-foreground rounded-sm"
        >
          {doc.raw_md ?? ""}
        </pre>
        /* eslint-enable jsx-a11y/no-noninteractive-tabindex */
      )}
    </RepoFrame>
  );
}
