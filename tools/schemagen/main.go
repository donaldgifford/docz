package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "schemagen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("schemagen", flag.ContinueOnError)
	schemaDir := flags.String("schema", "schema", "directory holding the schema files")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if _, err := Load(*schemaDir); err != nil {
		return err
	}

	return nil
}
