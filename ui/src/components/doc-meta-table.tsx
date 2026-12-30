import {
  DetailsGrid,
  type Detail,
} from "@donaldgifford/design-system/blocks/details-grid";
import { Disclosure } from "@donaldgifford/design-system/blocks/disclosure";
import {
  SegmentedControl,
  type SegmentOption,
} from "@donaldgifford/design-system/blocks/segmented-control";
import { buttonVariants } from "@donaldgifford/design-system/components/button";
import { Link } from "react-router";

import { getGetDocUrl } from "@/api/__generated__/docz-api";

import type { Document } from "@/api/__generated__/docz-api.schemas";
import type { DocFormat } from "@/components/doc-rail";

/*
 * The reader's details (DESIGN-0032 §4, IMPL-0036 Phase 5): what the
 * Document DTO says about a document that its header does not, in a
 * disclosure that sits closed beside Lifecycle. The header carries the
 * status, author, and created date; this carries the type, the
 * repository, the source path, and the two views of the document. It
 * was an open table under the header, which pushed the document down
 * the page for facts a reader seldom wants.
 *
 * Closed, it shows the repository. Its rows are the design system's
 * DetailsGrid in the `list` layout, where a value wraps (a source path
 * is long), and they are not in the DOM until it opens.
 *
 * The format switch is the design system's SegmentedControl
 * (DESIGN-0028 §7): two views of one document. `json` is not a third
 * view but a link out to the API's own answer, so it sits beside it.
 */

const FORMATS: readonly SegmentOption<DocFormat>[] = [
  { value: "html", label: "html" },
  { value: "md", label: "md" },
];

export function DocDetails({
  doc,
  format,
  onFormatChange,
}: {
  doc: Document;
  format: DocFormat;
  onFormatChange: (format: DocFormat) => void;
}) {
  const [owner = "", name = ""] = doc.repo.split("/", 2);
  const jsonUrl = getGetDocUrl(owner, name, doc.type, doc.doc_id);

  const details: Detail[] = [
    { label: "Type", value: `${doc.type} · ${doc.doc_id}` },
    {
      label: "Repo",
      value: (
        <Link
          to={`/${doc.repo}`}
          className="text-primary underline decoration-primary/40 underline-offset-3 hover:decoration-primary"
        >
          {doc.repo}
        </Link>
      ),
    },
    {
      label: "Source",
      value: <span className="font-mono text-xs break-all">{doc.path}</span>,
    },
    {
      label: "View",
      value: (
        <span className="flex items-center gap-2 font-mono">
          <SegmentedControl
            label="Document format"
            options={FORMATS}
            value={format}
            onValueChange={onFormatChange}
          />
          <a
            href={jsonUrl}
            className={buttonVariants({ variant: "outline", size: "sm" })}
          >
            json
          </a>
        </span>
      ),
    },
  ];

  return (
    <Disclosure className="mb-6" label="Details" value={doc.repo}>
      <DetailsGrid layout="list" items={details} />
    </Disclosure>
  );
}
