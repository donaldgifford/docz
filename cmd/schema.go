package cmd

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	clischema "github.com/donaldgifford/docz/v3/api/cli"
	docschema "github.com/donaldgifford/docz/v3/api/schema"
	"github.com/donaldgifford/docz/v3/pkg/docz/config"
)

const formatYAML = "yaml"

// schemaCore is the argument that prints what belongs to no type.
const schemaCore = "core"

var schemaFormat string

var schemaCmd = &cobra.Command{
	Use:   "schema [type]",
	Short: "Print the schema documents are checked against",
	Long: `Print docz's document schema: what a document of each type carries, and
every rule a check can report.

With no argument, the types that have a schema and the schema set's
version. With a type, that type's statuses, regions, marker skeleton, and
rules. "core" prints what belongs to no type: the marker prefix, the
frontmatter keys, the readers, and the core rules.

The schema is the one built into this docz; it does not read the
repository. --format json prints the files under api/schema, whose shape is
api/schema/schema.schema.json, and the list is governed by
api/cli/schema.schema.json.

Exit codes:
  0  printed
  2  an unknown type or a bad --format`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		return getRunner().schema(schemaFormat, args)
	},
}

func init() {
	schemaCmd.Flags().StringVar(&schemaFormat, "format", formatYAML,
		"output format: yaml or json")
	rootCmd.AddCommand(schemaCmd)
}

// schemaList is the whole of `docz schema --format json`.
type schemaList struct {
	SchemaVersion int      `json:"schema_version"`
	SchemaSet     int      `json:"schema_set_version"`
	Types         []string `json:"types"`
}

func (r *Runner) schema(format string, args []string) error {
	format = strings.ToLower(format)
	if format != formatYAML && format != formatJSON {
		return exitErrorf(errExitCode2,
			"invalid --format %q (want %q or %q)", format, formatYAML, formatJSON)
	}

	raw, err := schemaBytes(args)
	if err != nil {
		return err
	}

	if format == formatYAML {
		if raw, err = jsonToYAML(raw); err != nil {
			return err
		}
	}

	_, err = r.Out.Write(raw)

	return err
}

// schemaBytes returns the JSON the arguments ask for: the list, the core,
// or one type's schema.
func schemaBytes(args []string) ([]byte, error) {
	if len(args) == 0 {
		raw, err := json.MarshalIndent(schemaList{
			SchemaVersion: clischema.SchemaVersionSchema,
			SchemaSet:     docschema.Version(),
			Types:         docschema.Names(),
		}, "", "  ")
		if err != nil {
			return nil, err
		}

		return append(raw, '\n'), nil
	}

	name := strings.ToLower(args[0])
	if name == schemaCore {
		return docschema.Core(), nil
	}

	// An alias names its type here as it does everywhere else.
	if def, ok := config.LookupDocType(name); ok {
		name = def.Name
	}

	names := docschema.Names()
	if !slices.Contains(names, name) {
		return nil, exitErrorf(errExitCode2,
			"no schema for type %q (want %s, or %s)", args[0], strings.Join(names, ", "), schemaCore)
	}

	return docschema.Type(name)
}

// jsonToYAML rewrites a JSON document as block-style YAML with its keys in
// the order the JSON has them, which a decode into a map would lose.
func jsonToYAML(raw []byte) ([]byte, error) {
	var node yaml.Node

	// JSON is YAML, so the YAML parser reads it, and keeps the order.
	if err := yaml.Unmarshal(raw, &node); err != nil {
		return nil, fmt.Errorf("reading the schema: %w", err)
	}

	blockStyle(&node)

	var b strings.Builder

	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)

	if err := enc.Encode(&node); err != nil {
		return nil, fmt.Errorf("writing the schema: %w", err)
	}

	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("writing the schema: %w", err)
	}

	return []byte(b.String()), nil
}

// blockStyle clears the flow and quoting styles a node read from JSON
// carries, so the encoder writes block YAML and quotes only what needs it.
func blockStyle(node *yaml.Node) {
	node.Style = 0

	for _, child := range node.Content {
		blockStyle(child)
	}
}
