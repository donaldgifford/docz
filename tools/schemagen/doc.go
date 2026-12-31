// Command schemagen reads a directory of schema files and writes what they
// describe: the code catalogue as Go data, the code constants of each
// package that emits a rule, and one markdown page of every code
// (DESIGN-0033 §4).
//
// It is general. It takes the schema directory and the root to write under
// as arguments, every output path comes from the schema files themselves,
// and this package names no package of the module it generates for. The one
// thing it assumes of the catalogue's package is that it declares a
// Severity type with Error and Warning values.
//
// The schema files are HCL and are read here and nowhere else: nothing
// under pkg/ imports an HCL parser (pkg/doczcore/layer_test.go).
//
//	schemagen -schema schema -root .          # write
//	schemagen -schema schema -root . -check   # exit 1 if any file would change
package main
