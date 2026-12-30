/*
 * The page `docz export html` writes, as DESIGN-0032 §6 has it: the
 * reader's document and rail under a top bar, with no sidebar. Go writes
 * the real one; this draws the target with the same parts.
 */
import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";
import { Badge } from "@donaldgifford/design-system/components/badge";
import { ModeToggle } from "@donaldgifford/design-system/shell/mode-toggle";
import { TopBarLayout } from "@donaldgifford/design-system/shell/top-bar";

import { useGetDoc } from "@/api/__generated__/docz-api";
import { TypeDot } from "@/components/badges";
import { TocList } from "@/components/doc-rail";
import { DocSurface } from "@/components/doc-surface";
import { useAppearance } from "@/lib/appearance";
import { typeColor } from "@/lib/colors";

import { DocumentHeader, DocumentView, useLayout } from "./document-view";

export const SAMPLE = ["donaldgifford", "docz-site", "impl", "IMPL-0001"] as const;

export function Component() {
  const query = useGetDoc(...SAMPLE);
  const doc = query.data?.status === 200 ? query.data.data : undefined;
  const view = useLayout(doc);
  const { mode, toggleMode } = useAppearance();
  if (doc === undefined || view === undefined) return null;

  return (
    <div className="min-h-screen bg-background text-foreground">
      <TopBarLayout
        start={
          <span className="flex items-center gap-2 font-mono text-xs text-muted-foreground">
            <TypeDot type={doc.type} />
            docz-site
            <span>·</span>
            <span className="text-foreground">Implementation plan</span>
          </span>
        }
        end={
          <>
            <Badge variant="outline">{doc.doc_id}</Badge>
            <Badge variant="info">In Progress</Badge>
            <ModeToggle mode={mode} onToggle={toggleMode} />
          </>
        }
      />
      <div className="mx-auto grid w-full max-w-[1062px] grid-cols-1 px-5 py-7 min-[1181px]:grid-cols-[minmax(0,1fr)_190px] min-[1181px]:gap-x-12">
        <main className="min-w-0">
          <DocumentHeader doc={doc} summary={view.layout.summary} status="In Progress" />
          <div className="mb-8 border-b border-border" />
          <Disclosure className="mb-6 min-[1181px]:hidden" label="On this page" value={`${String(view.toc.length)} sections`}>
            <TocList toc={view.toc} label="Sections" />
          </Disclosure>
          <DocSurface accent={typeColor(doc.type)}>
            <DocumentView layout={view.layout} />
          </DocSurface>
          <footer className="mt-12 flex flex-wrap gap-x-5 gap-y-1 border-t border-border pt-4 font-mono text-xs text-muted-foreground">
            <span>{doc.path}</span>
            <span>sha256:{doc.content_hash.slice(0, 12)}…</span>
            <span>docz 2.10.0</span>
          </footer>
        </main>
        <aside className="hidden min-[1181px]:block">
          <div className="sticky top-[64px]">
            <TocList toc={view.toc} />
          </div>
        </aside>
      </div>
    </div>
  );
}
