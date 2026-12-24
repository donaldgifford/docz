package githubapp

import (
	"context"
	"crypto/sha1" //nolint:gosec // git names a blob by its SHA-1; this is identity, not security.
	"encoding/hex"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/google/go-github/v88/github"
)

// A GraphQL read holds at most this much, so one request stays well inside
// GitHub's time limit. A larger file is read alone, over REST.
const (
	maxBatchFiles = 50
	maxBatchBytes = 2 << 20
)

// graphqlBlob is the Blob fields readBlobs asks for.
type graphqlBlob struct {
	Text        *string `json:"text"`
	IsBinary    *bool   `json:"isBinary"`
	IsTruncated bool    `json:"isTruncated"`
}

// readBlobs returns the content of every entry, keyed by git SHA. It reads them
// in GraphQL batches and falls back to one REST request for each file GraphQL
// could not give exactly. Files are asked for by the SHA the tree listed, so a
// push while this runs cannot mix two versions.
func (c *Client) readBlobs(
	ctx context.Context, owner, name string, entries []*github.TreeEntry,
) (map[string][]byte, error) {
	contents := make(map[string][]byte, len(entries))
	batches, single := batchEntries(entries)

	batched := 0
	for _, batch := range batches {
		found, err := c.readBatch(ctx, owner, name, batch)
		if err != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("read blobs of %s/%s: %w", owner, name, ctx.Err())
			}
			// REST has its own limit and its own endpoints, so a batch that failed
			// is slower, not lost.
			slog.WarnContext(ctx, "batched read failed; reading its files one at a time",
				"repo", owner+"/"+name, "files", len(batch), "err", err)
		}
		for _, e := range batch {
			content, ok := found[e.GetSHA()]
			if !ok {
				single = append(single, e)
				continue
			}
			contents[e.GetSHA()] = content
			batched++
		}
	}

	for _, e := range single {
		content, err := c.fetchBlob(ctx, owner, name, e.GetSHA())
		if err != nil {
			return nil, fmt.Errorf("fetch %s: %w", e.GetPath(), err)
		}
		contents[e.GetSHA()] = content
	}

	slog.DebugContext(ctx, "read files from github",
		"repo", owner+"/"+name, "batched", batched, "single", len(single), "batches", len(batches))
	return contents, nil
}

// batchEntries splits entries into batches within both limits, in order. Two
// paths with one SHA are read once. A file over the byte limit is returned in
// single instead.
func batchEntries(entries []*github.TreeEntry) (batches [][]*github.TreeEntry, single []*github.TreeEntry) {
	var (
		batch []*github.TreeEntry
		bytes int
		seen  = make(map[string]bool, len(entries))
	)
	for _, e := range entries {
		if seen[e.GetSHA()] {
			continue
		}
		seen[e.GetSHA()] = true

		size := e.GetSize()
		if size > maxBatchBytes {
			single = append(single, e)
			continue
		}
		if len(batch) == maxBatchFiles || bytes+size > maxBatchBytes {
			batches = append(batches, batch)
			batch, bytes = nil, 0
		}
		batch = append(batch, e)
		bytes += size
	}
	if len(batch) > 0 {
		batches = append(batches, batch)
	}
	return batches, single
}

// readBatch reads one batch with one GraphQL request. The result leaves out
// each file whose text is missing, cut short, binary, or not byte for byte what
// the tree's SHA names.
func (c *Client) readBatch(
	ctx context.Context, owner, name string, batch []*github.TreeEntry,
) (map[string][]byte, error) {
	var params, fields strings.Builder
	vars := map[string]any{"owner": owner, "name": name}
	for i, e := range batch {
		n := strconv.Itoa(i)
		params.WriteString(",$o" + n + ":GitObjectID!")
		fields.WriteString("f" + n + ":object(oid:$o" + n + "){...on Blob{text isBinary isTruncated}}\n")
		vars["o"+n] = e.GetSHA()
	}
	query := "query($owner:String!,$name:String!" + params.String() + "){repository(owner:$owner,name:$name){\n" +
		fields.String() + "}}"

	var data struct {
		Repository map[string]*graphqlBlob `json:"repository"`
	}
	fieldErrs, err := c.graphql(ctx, query, vars, &data)
	if err != nil {
		return nil, err
	}
	for i := range fieldErrs {
		slog.DebugContext(ctx, "github could not read one field of a batch",
			"repo", owner+"/"+name, "field", fieldErrs[i].key(1), "err", &fieldErrs[i])
	}

	found := make(map[string][]byte, len(batch))
	for i, e := range batch {
		if text, ok := data.Repository["f"+strconv.Itoa(i)].exact(e.GetSHA()); ok {
			found[e.GetSHA()] = text
		}
	}
	return found, nil
}

// exact returns the blob's bytes when they are the ones sha names. GraphQL
// gives text, so a file that is not UTF-8 comes back altered; hashing what
// arrived catches that and anything else.
func (b *graphqlBlob) exact(sha string) ([]byte, bool) {
	if b == nil || b.Text == nil || b.IsTruncated || (b.IsBinary != nil && *b.IsBinary) {
		return nil, false
	}
	content := []byte(*b.Text)
	return content, gitBlobSHA(content) == sha
}

// gitBlobSHA is the name git gives a blob with this content.
func gitBlobSHA(content []byte) string {
	h := sha1.New() //nolint:gosec // see the import.
	h.Write([]byte("blob " + strconv.Itoa(len(content)) + "\x00"))
	h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}
