package investigation_test

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/investigation"
)

// TestCorpusCRLFTwins pins DESIGN-0030 part 1 for this package: a document
// checked out with CRLF line endings gives the Doc and the findings of the
// LF document git stores, line numbers included.
//
// The twins are made in memory from both copies of every fixture, the
// snapshot and its marked sibling, so the corpus on disk stays LF and a new
// fixture is covered without anybody adding a second file.
func TestCorpusCRLFTwins(t *testing.T) {
	t.Parallel()

	for _, name := range corpus(t) {
		for _, suffix := range []string{origSuffix, docSuffix} {
			t.Run(name+suffix, func(t *testing.T) {
				t.Parallel()

				lf := readFixture(t, name+suffix)
				if bytes.IndexByte(lf, '\r') >= 0 {
					t.Fatal("fixture holds a carriage return, want an LF file")
				}

				crlf := bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n"))

				want, wantErr := investigation.Parse(lf)
				got, err := investigation.Parse(crlf)

				if fmt.Sprint(err) != fmt.Sprint(wantErr) {
					t.Fatalf("Parse(CRLF twin) error = %v, want %v", err, wantErr)
				}

				if !reflect.DeepEqual(got, want) {
					t.Errorf("Parse(CRLF twin) = %+v, want the LF document's %+v", got, want)
				}

				gotFindings, wantFindings := investigation.Validate(crlf), investigation.Validate(lf)
				if !reflect.DeepEqual(gotFindings, wantFindings) {
					t.Errorf("Validate(CRLF twin) = %v, want the LF document's %v",
						gotFindings, wantFindings)
				}
			})
		}
	}
}
