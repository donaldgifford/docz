package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "schemagen:", err)
		os.Exit(1)
	}
}

// errStale is what a -check run returns when a generated file differs from
// what the schema says it should be.
var errStale = errors.New("generated files are out of date; run the generator and commit the result")

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("schemagen", flag.ContinueOnError)
	schemaDir := flags.String("schema", "schema", "directory holding the schema files")
	root := flags.String("root", ".", "directory the schema's output paths are relative to")
	check := flags.Bool("check", false, "write nothing; exit 1 if any generated file would change")

	if err := flags.Parse(args); err != nil {
		return err
	}

	schema, err := Load(*schemaDir)
	if err != nil {
		return err
	}

	files, err := Generate(&schema)
	if err != nil {
		return err
	}

	if err := Splice(&schema, *root, files); err != nil {
		return err
	}

	if *check {
		return checkFiles(*root, files, out)
	}

	return writeFiles(*root, files, out)
}

// Files is what a run generates: content by path, relative to the root.
type Files map[string][]byte

// paths returns the generated paths in a stable order.
func (f Files) paths() []string {
	paths := make([]string, 0, len(f))
	for path := range f {
		paths = append(paths, path)
	}

	sort.Strings(paths)

	return paths
}

// Generate builds every output the schema describes. It touches no file.
func Generate(schema *Schema) (Files, error) {
	files := make(Files)

	for _, gen := range generators {
		if err := gen(schema, files); err != nil {
			return nil, err
		}
	}

	return files, nil
}

// generators is every output, in the order they run. Each adds its files to
// the set; none reads what another wrote. Splice, which run calls after
// them, is the one output that is part of a file somebody else writes.
var generators = []func(*Schema, Files) error{
	genCatalogue,
	genCodes,
	genPage,
	genJSON,
	genConfigSchema,
	genKeys,
	genSwitch,
	genHeadings,
	genSkeletons,
	genDoc,
	genKinds,
	genLayout,
}

// File and directory modes for what the generator writes.
const (
	fileMode fs.FileMode = 0o644
	dirMode  fs.FileMode = 0o750
)

func writeFiles(root string, files Files, out io.Writer) error {
	for _, path := range files.paths() {
		full := filepath.Join(root, filepath.FromSlash(path))

		if existing, err := os.ReadFile(full); err == nil && bytes.Equal(existing, files[path]) {
			continue
		}

		if err := os.MkdirAll(filepath.Dir(full), dirMode); err != nil {
			return fmt.Errorf("create the directory for %s: %w", path, err)
		}

		if err := os.WriteFile(full, files[path], fileMode); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}

		report(out, "wrote", path)
	}

	return nil
}

func checkFiles(root string, files Files, out io.Writer) error {
	stale := false

	for _, path := range files.paths() {
		existing, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))

		switch {
		case errors.Is(err, fs.ErrNotExist):
			report(out, "missing", path)
		case err != nil:
			return fmt.Errorf("read %s: %w", path, err)
		case !bytes.Equal(existing, files[path]):
			report(out, "stale", path)
		default:
			continue
		}

		stale = true
	}

	if stale {
		return errStale
	}

	return nil
}

// report prints one line about a path. A failed write to the report is not
// worth failing the run for: the files are what the run is for.
func report(out io.Writer, what, path string) {
	fmt.Fprintln(out, what, path) //nolint:errcheck // a report line, as every command's.
}
