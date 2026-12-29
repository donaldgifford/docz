/* The reader's document route, as DESIGN-0032 has it. */
import { DetailsGrid } from "@donaldgifford/design-system/blocks/details-grid";
import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";
import { SegmentedControl } from "@donaldgifford/design-system/blocks/segmented-control";
import { buttonVariants } from "@donaldgifford/design-system/components/button";
import { useState } from "react";
import { Link, useParams } from "react-router";

import { useGetDoc } from "@/api/__generated__/docz-api";
import { LifecycleRail, TocList } from "@/components/doc-rail";
import { DocSurface } from "@/components/doc-surface";
import { RepoFrame } from "@/components/repo-frame";
import { typeColor } from "@/lib/colors";

import { DocumentHeader, DocumentView, useLayout } from "./document-view";

const FORMATS = [
  { value: "html", label: "html" },
  { value: "md", label: "md" },
] as const;

export function Component() {
  const { owner = "", repo = "", type = "", docId = "" } = useParams();
  const query = useGetDoc(owner, repo, type, docId);
  const doc = query.data?.status === 200 ? query.data.data : undefined;
  const view = useLayout(doc);
  const [format, setFormat] = useState<"html" | "md">("html");
  const repoId = `${owner}/${repo}`;

  if (doc === undefined || view === undefined) {
    return (
      <RepoFrame
        crumbs={[{ label: repoId, to: `/${repoId}` }, { label: docId }]}
      >
        {null}
      </RepoFrame>
    );
  }
  const file = doc.path.split("/").at(-1) ?? doc.path;

  return (
    <RepoFrame
      crumbs={[
        { label: repoId, to: `/${repoId}` },
        { label: doc.type, to: `/${repoId}/${doc.type}` },
        { label: file },
      ]}
      rail={<TocList toc={view.toc} />}
    >
      <DocumentHeader
        doc={doc}
        summary={view.layout.summary}
        status="In Progress"
      />

      {/* Question 7: two closed disclosures under the header. */}
      <div className="mb-8 grid items-start gap-2 border-b border-border pb-8 sm:grid-cols-2 [&>*]:mb-0">
        <LifecycleRail
          owner={owner}
          name={repo}
          typeName={doc.type}
          currentStatus="In Progress"
        />
        <Disclosure label="Details" value={doc.repo}>
          <DetailsGrid
            layout="list"
            items={[
              { label: "Type", value: `${doc.type} · ${doc.doc_id}` },
              {
                label: "Repo",
                value: (
                  <Link
                    to={`/${doc.repo}`}
                    className="text-primary underline decoration-primary/40 underline-offset-3"
                  >
                    {doc.repo}
                  </Link>
                ),
              },
              {
                label: "Source",
                value: (
                  <span className="font-mono text-xs break-all">
                    {doc.path}
                  </span>
                ),
              },
              {
                label: "View",
                value: (
                  <span className="flex items-center gap-2 font-mono">
                    <SegmentedControl
                      label="Document format"
                      options={FORMATS}
                      value={format}
                      onValueChange={setFormat}
                    />
                    <a
                      href="#json"
                      className={buttonVariants({
                        variant: "outline",
                        size: "sm",
                      })}
                    >
                      json
                    </a>
                  </span>
                ),
              },
            ]}
          />
        </Disclosure>
      </div>

      <Disclosure
        className="mb-6 min-[1181px]:hidden"
        label="On this page"
        value={`${String(view.toc.length)} sections`}
      >
        <TocList toc={view.toc} label="Sections" />
      </Disclosure>

      <DocSurface accent={typeColor(doc.type)}>
        <DocumentView layout={view.layout} />
      </DocSurface>
    </RepoFrame>
  );
}
