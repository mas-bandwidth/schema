//go:build schema_leg_kotlin

// Command schema generates kotlin source from a checked schema unit.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mas-bandwidth/schema/v3/compiler"
)

func generate(args []string) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	language := flags.String("lang", "kotlin", "target language")
	out := flags.String("out", "", "output directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *language != "kotlin" || *out == "" {
		return fmt.Errorf("usage: schema generate --lang kotlin --out DIR UNIT")
	}
	paths, err := compiler.GatherPaths(flags.Args())
	if err != nil {
		return err
	}
	c := compiler.New()
	c.SchemaLock = true
	c.TablesBaseline = true
	unit, err := c.Load(paths)
	if err != nil {
		return err
	}
	files, err := compiler.Generate(unit)
	if err != nil {
		return err
	}
	for name := range files {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("invalid generated path %q", name)
		}
	}
	for name, content := range files {
		path := filepath.Join(*out, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, content, 0644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "generate" {
		fmt.Fprintln(os.Stderr, "usage: schema generate --lang kotlin --out DIR UNIT")
		os.Exit(2)
	}
	if err := generate(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
