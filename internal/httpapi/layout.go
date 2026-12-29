package httpapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v2/internal/store"
	"github.com/donaldgifford/docz/v2/pkg/layout"
)

// getDocLayout serves one document's layout model (DESIGN-0032 §8): its
// sections, the component that draws each, and that component's facts,
// computed per request from the stored markdown with the type's heading
// spec. It resolves the repository, type, and document exactly as getDoc
// does, so a document the caller may not read is the same 404.
func (h *Handler) getDocLayout(w http.ResponseWriter, r *http.Request) {
	repo, doc, ok := h.resolveDoc(w, r)
	if !ok {
		return
	}

	out, err := buildLayout(&repo, &doc)
	if err != nil {
		// A stored document always has frontmatter and LF endings (ingest
		// parsed it), so a failure here is the server's, not the caller's.
		serverError(w, "lay out document", err)
		return
	}

	writeJSON(w, out)
}

// buildLayout computes one stored document's layout, with the eyebrow the
// fragment has: the repository's name and the type's label.
func buildLayout(repo *store.Repo, doc *store.Document) (layout.Layout, error) {
	return layout.Build([]byte(doc.RawMd), layout.Options{
		Spec: headingSpec(doc.Type),
		Type: doc.Type,
		Site: repo.Name,
	})
}

// resolveDoc resolves the repository (with authorization), the {type}
// segment, and the {doc_id} document of that type, writing a 404 and
// returning ok=false on any miss. getDocHTML and getDocLayout share it.
func (h *Handler) resolveDoc(w http.ResponseWriter, r *http.Request) (repo store.Repo, doc store.Document, ok bool) {
	repo, canonical, ok := h.resolveRepoType(w, r)
	if !ok {
		return store.Repo{}, store.Document{}, false
	}
	row, err := h.store.GetDocumentByID(r.Context(), repo.ID, chi.URLParam(r, "doc_id"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "document not found")
		return store.Repo{}, store.Document{}, false
	}
	if err != nil {
		serverError(w, "get document", err)
		return store.Repo{}, store.Document{}, false
	}
	if row.Document.Type != canonical {
		writeError(w, http.StatusNotFound, "document not found")
		return store.Repo{}, store.Document{}, false
	}

	return repo, row.Document, true
}
