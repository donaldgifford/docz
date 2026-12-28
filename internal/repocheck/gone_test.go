package repocheck

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donaldgifford/docz/v2/internal/githubapp/githubtest"
	"github.com/donaldgifford/docz/v2/internal/store"
)

// look is one check in a sequence, some time after the one before.
type look struct {
	after time.Duration
	setup func(gh *githubtest.Server, inst *githubtest.Installation)
}

func TestGone(t *testing.T) {
	t.Parallel()

	const own = "/repos/acme/served"
	gone := func(gh *githubtest.Server, inst *githubtest.Installation) {
		gh.Fail(nil)
		gh.Update(func() {
			delete(inst.Repos, "served")
			inst.Suspended, inst.ShortBy = false, 0
		})
	}
	failing := func(status int) func(*githubtest.Server, *githubtest.Installation) {
		return func(gh *githubtest.Server, inst *githubtest.Installation) {
			gone(gh, inst)
			gh.Fail(func(r *http.Request) int {
				if r.URL.Path == own {
					return status
				}
				return 0
			})
		}
	}
	with := func(change func(*githubtest.Installation)) func(*githubtest.Server, *githubtest.Installation) {
		return func(gh *githubtest.Server, inst *githubtest.Installation) {
			gone(gh, inst)
			gh.Update(func() { change(inst) })
		}
	}
	back := with(func(i *githubtest.Installation) { i.Repos["served"] = &githubtest.Repo{} })

	tests := []struct {
		name    string
		looks   []look
		marked  bool // not visible after the last look
		hidden  bool
		message string
	}{
		{"one look", []look{{0, gone}}, true, false, "still serves"},
		{"two looks too close", []look{{0, gone}, {9 * time.Minute, gone}}, true, false, "still serves"},
		{"two looks far enough apart", []look{{0, gone}, {10 * time.Minute, gone}}, true, true, ""},
		{"then a 403", []look{{0, gone}, {time.Hour, failing(403)}}, false, false, ""},
		{"then a 5xx", []look{{0, gone}, {time.Hour, failing(503)}}, false, false, ""},
		{"then a short listing", []look{{0, gone}, {time.Hour, with(func(i *githubtest.Installation) { i.ShortBy = 2 })}}, false, false, ""},
		{"then a suspended app", []look{{0, gone}, {time.Hour, with(func(i *githubtest.Installation) { i.Suspended = true })}}, false, false, ""},
		{"found when asked", []look{{0, gone}, {time.Hour, with(func(i *githubtest.Installation) {
			i.Repos["served"] = &githubtest.Repo{Hidden: true}
		})}}, false, false, ""},
		{"a rename is no evidence", []look{{0, with(func(i *githubtest.Installation) {
			i.Repos["served"] = &githubtest.Repo{RenamedTo: "acme/moved"}
		})}, {time.Hour, with(func(i *githubtest.Installation) {
			i.Repos["served"] = &githubtest.Repo{RenamedTo: "acme/moved"}
		})}}, true, false, "acme/moved"},
		{"seen again in between", []look{{0, gone}, {time.Hour, back}, {time.Hour, gone}}, true, false, "still serves"},
		{"the app uninstalled", []look{{0, func(gh *githubtest.Server, _ *githubtest.Installation) {
			gh.Uninstall(1)
		}}, {time.Hour, func(*githubtest.Server, *githubtest.Installation) {}}}, true, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gh := githubtest.New(t)
			inst := gh.Install(1, "acme")
			st := newMemStore(registeredRow(7, "served"))
			svc := newService(t, gh, st)
			now := time.Now()
			svc.now = func() time.Time { return now }

			for _, l := range tt.looks {
				now = now.Add(l.after)
				l.setup(gh, inst)
				st.pending, st.missing = 1, map[int64]string{}
				if err := svc.Run(t.Context()); err != nil {
					t.Fatalf("Run: %v", err)
				}
			}

			message, marked := st.missing[7]
			if marked != tt.marked || !strings.Contains(message, tt.message) {
				t.Errorf("last look marked = %v %q, want %v %q", marked, message, tt.marked, tt.message)
			}
			if got := slices.Contains(st.hidden, "acme/served"); got != tt.hidden {
				t.Errorf("hidden = %v, want %v", st.hidden, tt.hidden)
			}
		})
	}
}

// A repository that is already hidden has nothing left to find out.
func TestGoneSkipsHidden(t *testing.T) {
	t.Parallel()

	gh := githubtest.New(t)
	gh.Install(1, "acme")
	row := registeredRow(7, "served")
	row.Hidden, row.State = true, string(store.IngestNotVisible)
	st := newMemStore(row)

	run(t, gh, st)

	if len(st.missing) != 0 || len(st.hidden) != 0 {
		t.Errorf("missing %v, hidden %v, want the row left alone", st.missing, st.hidden)
	}
	for _, r := range gh.Requests() {
		if strings.Contains(r, "/repos/") {
			t.Errorf("asked GitHub about it: %s", r)
		}
	}
}
