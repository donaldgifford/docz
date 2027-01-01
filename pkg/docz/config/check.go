package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// CheckOptions is what Check cannot read from the file.
type CheckOptions struct {
	// Private says the repository is known to be private, which makes a
	// file that names no scope under access an error. A caller that does
	// not know, as the CLI does not, leaves it false and gets a warning.
	Private bool
}

// removedType is the built-in type v2 removed (ADR-0003). A file that
// still declares it gets a custom type and one finding saying so.
const removedType = "plan"

// Check reads a .docz.yaml's bytes and returns the configuration with
// everything wrong with the file, as findings: what Validate reports, on
// the lines the keys are written at, and what only the bytes show, which
// is a file that does not parse, a key docz does not read, a block every
// repository must write out, and a plan block.
//
// It is ParseBytes and Validate for a caller that wants findings for the
// file and not for the Config. A file that does not parse is one
// config.unparseable finding and the default configuration. A type that
// is not built in is not reported: a custom type is a repository's to
// declare. The findings are sorted by line.
func Check(raw []byte, opts CheckOptions) (Config, []finding.Finding) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return DefaultConfig(), []finding.Finding{unparseable(err)}
	}

	// The struct decode refuses what a node tree accepts: a key written
	// twice, and a value of the wrong type.
	cfg, err := ParseBytes(raw)
	if err != nil {
		return DefaultConfig(), []finding.Finding{unparseable(err)}
	}

	root := &yaml.Node{Kind: yaml.MappingNode}
	if len(doc.Content) > 0 && doc.Content[0].Kind == yaml.MappingNode {
		root = doc.Content[0]
	}

	found := unknownKeys(root, knownKeys, "")
	found = append(found, removedTypes(root)...)
	found = append(found, missingBlocks(root, knownKeys, "", opts)...)

	for _, f := range cfg.Validate() {
		if f.Code == finding.CodeConfigTypeCustom {
			continue
		}

		f.Line = lineOf(root, f.Kind)
		found = append(found, f)
	}

	finding.Sort(found)

	return cfg, found
}

// yamlLine finds the line a yaml.v3 error names.
var yamlLine = regexp.MustCompile(`line (\d+)`)

// unparseable is the one finding of a file that does not parse, at the
// line the parser named when it named one.
func unparseable(err error) finding.Finding {
	detail := strings.Join(strings.Fields(strings.TrimPrefix(err.Error(), "yaml: ")), " ")

	line := 0
	if m := yamlLine.FindStringSubmatch(detail); m != nil {
		line, _ = strconv.Atoi(m[1]) //nolint:errcheck // the pattern matched digits
	}

	return finding.Finding{
		Code:     finding.CodeConfigUnparseable,
		Severity: finding.SeverityOf(finding.CodeConfigUnparseable),
		Line:     line,
		Detail:   detail,
	}
}

// entries walks a mapping node's keys and values in file order. A merge
// key is skipped: what it brings in is written somewhere else.
func entries(node *yaml.Node, visit func(key, value *yaml.Node)) {
	if node == nil || node.Kind != yaml.MappingNode {
		return
	}

	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "<<" {
			continue
		}

		visit(node.Content[i], node.Content[i+1])
	}
}

// child returns the value a mapping holds under name, or nil.
func child(node *yaml.Node, name string) *yaml.Node {
	var out *yaml.Node

	entries(node, func(key, value *yaml.Node) {
		if out == nil && key.Value == name {
			out = value
		}
	})

	return out
}

// lineOf returns the line a dotted key is written at, following the path
// as far as the file has it: "types.rfc" is the rfc key's line, and the
// types key's when the file has no rfc under it. Zero when the first
// element is not in the file.
func lineOf(root *yaml.Node, path string) int {
	line := 0
	node := root

	for _, name := range strings.Split(path, ".") {
		var next *yaml.Node

		entries(node, func(key, value *yaml.Node) {
			if next == nil && key.Value == name {
				line = key.Line
				next = value
			}
		})

		if next == nil {
			break
		}

		node = next
	}

	return line
}

// unknownKeys reports every key under node that keys does not hold, and
// descends into the objects and maps it does.
func unknownKeys(node *yaml.Node, keys []Key, prefix string) []finding.Finding {
	var found []finding.Finding

	entries(node, func(key, value *yaml.Node) {
		known := lookupKey(keys, key.Value)
		if known == nil {
			detail := fmt.Sprintf("%s is not a key docz reads", prefix+key.Value)
			if near := nearestKey(keys, key.Value); near != "" {
				detail += fmt.Sprintf("; did you mean %s?", prefix+near)
			}

			found = append(found, finding.Finding{
				Code:     finding.CodeConfigKeyUnknown,
				Severity: finding.SeverityOf(finding.CodeConfigKeyUnknown),
				Line:     key.Line,
				Kind:     prefix + key.Value,
				Detail:   detail,
			})

			return
		}

		path := prefix + key.Value + "."

		switch known.Type {
		case KeyObject:
			found = append(found, unknownKeys(value, known.Keys, path)...)
		case KeyMap:
			// Any name is allowed, a custom type's included, and each
			// holds the same keys.
			entries(value, func(name, entry *yaml.Node) {
				found = append(found, unknownKeys(entry, known.Keys, path+name.Value+".")...)
			})
		}
	})

	return found
}

func lookupKey(keys []Key, name string) *Key {
	for i := range keys {
		if keys[i].Name == name {
			return &keys[i]
		}
	}

	return nil
}

// nearestKey returns the one key within two edits of name, and "" when
// there is none or more than one is as close.
func nearestKey(keys []Key, name string) string {
	const within = 2

	best, bestAt, tied := "", within+1, false

	for i := range keys {
		switch d := editDistance(keys[i].Name, name); {
		case d < bestAt:
			best, bestAt, tied = keys[i].Name, d, false
		case d == bestAt:
			tied = true
		}
	}

	if bestAt > within || tied {
		return ""
	}

	return best
}

// editDistance is the Levenshtein distance between two strings, by byte.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i

		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}

			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}

		prev = cur
	}

	return prev[len(b)]
}

// removedTypes reports a plan block under types.
func removedTypes(root *yaml.Node) []finding.Finding {
	var found []finding.Finding

	entries(child(root, keyTypes), func(name, _ *yaml.Node) {
		if name.Value != removedType {
			return
		}

		found = append(found, finding.Finding{
			Code:     finding.CodeConfigTypeRemoved,
			Severity: finding.SeverityOf(finding.CodeConfigTypeRemoved),
			Line:     name.Line,
			Kind:     keyTypes + "." + removedType,
			Detail: "plan was a built-in type through v1 and was removed in v2; " +
				"this block is read as a custom type",
		})
	})

	return found
}

// missingBlocks reports each key the tree marks required that the file
// does not really write: ParseBytes fills in whatever is missing, so only
// the bytes say. A key required always is an error. A key required of a
// private repository is an error when the caller says it is private, and
// a warning under its own code when the caller cannot know.
func missingBlocks(node *yaml.Node, keys []Key, prefix string, opts CheckOptions) []finding.Finding {
	var found []finding.Finding

	for i := range keys {
		key := &keys[i]
		value := child(node, key.Name)
		path := prefix + key.Name

		if key.Type == KeyObject {
			found = append(found, missingBlocks(value, key.Keys, path+".", opts)...)
		}

		if key.Required == "" || written(value, key.Type) {
			continue
		}

		code := finding.CodeConfigBlockMissing
		detail := path + " is not written out, and every repository must declare it"

		switch {
		case key.Required == RequiredPrivate && opts.Private:
			detail = path + " names nothing, and a private repository must declare it"
		case key.Required == RequiredPrivate:
			code = finding.CodeConfigAccessUnset
			detail = path + " names nothing; docz-api refuses a private repository without it"
		}

		found = append(found, finding.Finding{
			Code:     code,
			Severity: finding.SeverityOf(code),
			Line:     lineOf(node, key.Name),
			Kind:     path,
			Detail:   detail,
		})
	}

	return found
}

// written reports whether a value is really in the file: present, not
// null, and, for a map or a list, holding something. A list of strings
// that are all blank holds nothing.
func written(value *yaml.Node, typ string) bool {
	if value == nil || value.Tag == "!!null" {
		return false
	}

	switch typ {
	case KeyMap, KeyObject, KeyStringMap:
		return value.Kind == yaml.MappingNode && len(value.Content) > 0
	case KeyStrings:
		for _, item := range value.Content {
			if strings.TrimSpace(item.Value) != "" {
				return true
			}
		}

		return false
	default:
		return true
	}
}
