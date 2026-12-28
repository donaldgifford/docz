package adminapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/donaldgifford/docz/v2/internal/store"
)

type listDTO struct {
	Check *checkDTO `json:"check"` // null before the first one
	Repos []repoDTO `json:"repos"`
}

type checkDTO struct {
	ID          int64      `json:"id"`
	Status      string     `json:"status"`
	RequestedBy string     `json:"requested_by"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	Message     string     `json:"message"`
	Counts      countsDTO  `json:"counts"`
}

type countsDTO struct {
	Visible    int32 `json:"visible"`
	Registered int32 `json:"registered"`
	Probed     int32 `json:"probed"`
	WithConfig int32 `json:"with_config"`
	Errors     int32 `json:"errors"`
}

type repoDTO struct {
	Owner          string          `json:"owner"`
	Name           string          `json:"name"`
	State          string          `json:"state"`
	Registered     bool            `json:"registered"`
	Visible        bool            `json:"visible"`
	Hidden         bool            `json:"hidden"`
	Private        bool            `json:"private"`
	Archived       bool            `json:"archived"`
	Reason         string          `json:"reason"`
	Message        string          `json:"message"`
	Warnings       json.RawMessage `json:"warnings"`
	PublicRead     bool            `json:"public_read"`
	DocCount       int64           `json:"doc_count"`
	LastIngestedAt *time.Time      `json:"last_ingested_at"`
	LastAttemptAt  *time.Time      `json:"last_attempt_at"`
	CheckedAt      *time.Time      `json:"checked_at"`
	UpdatedAt      *time.Time      `json:"updated_at"`
}

func toCheckDTO(c *store.RepoCheck) checkDTO {
	return checkDTO{
		ID: c.ID, Status: c.Status, RequestedBy: c.RequestedBy, Message: c.Message,
		StartedAt: c.StartedAt.Time.UTC(), FinishedAt: timeOrNull(c.FinishedAt),
		Counts: countsDTO{
			Visible: c.Visible, Registered: c.Registered, Probed: c.Probed, WithConfig: c.WithConfig, Errors: c.Errors,
		},
	}
}

func toRepoDTO(r *store.ListTrackedReposRow) repoDTO {
	return repoDTO{
		Owner: r.Owner, Name: r.Name, State: r.State, Reason: r.Reason, Message: r.Message, Warnings: r.Warnings,
		Registered: r.Registered, Visible: r.Visible, Hidden: r.Hidden, Private: r.Private, Archived: r.Archived,
		PublicRead: r.PublicRead, DocCount: r.DocCount,
		LastIngestedAt: timeOrNull(r.LastIngestedAt), LastAttemptAt: timeOrNull(r.LastAttemptAt),
		CheckedAt: timeOrNull(r.CheckedAt), UpdatedAt: timeOrNull(r.UpdatedAt),
	}
}

func timeOrNull(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	utc := t.Time.UTC()
	return &utc
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("adminapi encode response", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.Debug("response write failed", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// serverError logs the cause and answers with an opaque 500.
func serverError(w http.ResponseWriter, r *http.Request, op string, err error) {
	slog.ErrorContext(r.Context(), "adminapi server error", "op", op, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
