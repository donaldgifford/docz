package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/donaldgifford/docz/v3/internal/docfindings"
	"github.com/donaldgifford/docz/v3/internal/store"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
	"github.com/donaldgifford/docz/v3/pkg/layout"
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
//
// Every error a check reports for the document is appended to the
// layout's problems, with its code, detail, and line (IMPL-0038 Phase 4):
// the same findings docz validate prints for it, against the
// configuration the repository's last ingest stored. A document with no
// error has the layout it had before, byte for byte.
func buildLayout(repo *store.Repo, doc *store.Document) (layout.Layout, error) {
	content := []byte(doc.RawMd)

	out, err := layout.Build(content, layout.Options{
		Spec: headingSpec(doc.Type),
		Type: doc.Type,
		Site: repo.Name,
	})
	if err != nil {
		return out, err
	}

	for _, f := range documentErrors(repo, doc) {
		out.Problems = append(out.Problems, layout.Problem{Code: f.Code, Message: f.Detail, Line: f.Line})
	}

	return out, nil
}

// layoutFindings holds each document's errors for as long as its content
// and its repository's configuration stay what they were. Checking the
// largest document in the fixtures takes about three times as long as
// laying it out (IMPL-0038 Phase 4's measurement), so the check runs once
// per version of a document and not once per request.
var layoutFindings = docfindings.NewCache(layoutFindingsLimit)

// layoutFindingsLimit is how many documents' errors the server keeps.
const layoutFindingsLimit = 4096

// documentErrors returns the errors a check reports for a stored
// document, from the cache when this version of it was checked before.
func documentErrors(repo *store.Repo, doc *store.Document) []finding.Finding {
	config := sha256.Sum256(repo.ConfigSnapshot)

	// The stored hash names the content. A row built without one, as a
	// test's is, is hashed here so two documents never share a key.
	content := doc.ContentHash
	if content == "" {
		sum := sha256.Sum256([]byte(doc.RawMd))
		content = hex.EncodeToString(sum[:])
	}

	key := content + "\x00" + doc.Type + "\x00" + doc.Path + "\x00" + hex.EncodeToString(config[:])

	return layoutFindings.Get(key, func() []finding.Finding {
		cfg := docfindings.ConfigFromSnapshot(repo.ConfigSnapshot)

		return docfindings.Errors(docfindings.Check(&cfg, doc.Type, doc.Path, []byte(doc.RawMd)))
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
