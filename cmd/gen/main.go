// Command gen writes the files of the site that come from transit (D7):
//
//   - src/data/generated/languages.json: each language of the command
//     transit, with its aliases, its file extensions, its Go package, the
//     source of its grammar and its code sample.
//   - src/data/generated/styles.json: the names of the styles.
//   - public/gallery/<language>.svg: the code sample of each language in the
//     styles onedark and github, as the command transit draws it.
//   - public/styles/<style>.svg: the code sample of Go in each style.
//
// It runs the command transit of the version that go.mod pins, with go tool
// transit, and it reads the code samples from the package samples of the same
// version. Run it in the repository root, after a change to the version of
// transit in go.mod:
//
//	go run ./cmd/gen
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xo/transit/samples"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

// The files and the directories that gen writes.
const (
	languagesFile = "src/data/generated/languages.json"
	stylesFile    = "src/data/generated/styles.json"
	galleryDir    = "public/gallery"
	stylesDir     = "public/styles"
)

// galleryStyles are the styles of the images of the gallery: a dark style and
// a light style.
var galleryStyles = []string{"onedark", "github"}

// styleSample is the language of the images of the styles.
const styleSample = "go"

// Language is a language of the command transit.
type Language struct {
	Name       string   `json:"name"`
	Aliases    []string `json:"aliases"`
	Extensions []string `json:"extensions"`
	Package    string   `json:"package"`
	Source     string   `json:"source"`
	Group      string   `json:"group"`
	Sample     string   `json:"sample"`
}

// Data is the content of languages.json.
type Data struct {
	Version   string     `json:"version"`
	Languages []Language `json:"languages"`
}

func run(ctx context.Context) error {
	version, err := transit(ctx, "--version")
	if err != nil {
		return err
	}
	languages, err := languages(ctx)
	if err != nil {
		return err
	}
	data := Data{Version: strings.TrimPrefix(strings.TrimSpace(string(version)), "transit "), Languages: languages}
	if err := writeJSON(languagesFile, data); err != nil {
		return err
	}
	out, err := transit(ctx, "styles")
	if err != nil {
		return err
	}
	styleNames := strings.Fields(string(out))
	if err := writeJSON(stylesFile, map[string]any{"version": data.Version, "styles": styleNames}); err != nil {
		return err
	}
	if err := replaceDir(galleryDir); err != nil {
		return err
	}
	for _, l := range languages {
		svg, err := transit(ctx, "preview", "-f", "svg", "--styles", strings.Join(galleryStyles, ","), "--columns", "2", l.Name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(galleryDir, l.Name+".svg"), svg, 0o644); err != nil {
			return fmt.Errorf("writing the image of %s: %w", l.Name, err)
		}
	}
	if err := replaceDir(stylesDir); err != nil {
		return err
	}
	for _, s := range styleNames {
		svg, err := transit(ctx, "preview", "-f", "svg", "--styles", s, "--columns", "1", styleSample)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stylesDir, s+".svg"), svg, 0o644); err != nil {
			return fmt.Errorf("writing the image of the style %s: %w", s, err)
		}
	}
	fmt.Printf("gen: transit %s, %d languages, %d styles\n", data.Version, len(languages), len(styleNames))
	return nil
}

// transit runs the command transit of go.mod with args, and returns its
// standard output.
func transit(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", append([]string{"tool", "transit", "--color", "never"}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("running transit %s: %w: %s", strings.Join(args, " "), err, stderr.Bytes())
	}
	return out, nil
}

// languages returns the languages that transit languages prints, in its
// order, with the package and the source of each one from packages.
func languages(ctx context.Context) ([]Language, error) {
	out, err := transit(ctx, "languages")
	if err != nil {
		return nil, err
	}
	table, err := parseLanguages(out)
	if err != nil {
		return nil, err
	}
	for i, l := range table {
		p, ok := packages[l.Name]
		if !ok {
			return nil, fmt.Errorf("the command has the language %s, and cmd/gen has no package for it: add it to packages", l.Name)
		}
		sample, ok := samples.Get(l.Name)
		if !ok {
			return nil, fmt.Errorf("the package samples has no sample of %s", l.Name)
		}
		table[i].Package, table[i].Source, table[i].Group = p.path, p.source, p.group
		table[i].Sample = string(sample)
	}
	return table, nil
}

// parseLanguages reads the table that transit languages prints: a header,
// then a line for each language, with columns at the offsets of the header.
func parseLanguages(out []byte) ([]Language, error) {
	sc := bufio.NewScanner(bytes.NewReader(out))
	if !sc.Scan() {
		return nil, fmt.Errorf("transit languages printed nothing")
	}
	header := sc.Text()
	aliases, extensions := strings.Index(header, "ALIASES"), strings.Index(header, "EXTENSIONS")
	if !strings.HasPrefix(header, "NAME") || aliases < 0 || extensions < aliases {
		return nil, fmt.Errorf("transit languages printed the header %q, want NAME ALIASES EXTENSIONS", header)
	}
	column := func(line string, from, to int) []string {
		if from >= len(line) {
			return []string{}
		}
		if to < 0 || to > len(line) {
			to = len(line)
		}
		return strings.Fields(line[from:to])
	}
	var table []Language
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		table = append(table, Language{
			Name:       strings.Join(column(line, 0, aliases), ""),
			Aliases:    column(line, aliases, extensions),
			Extensions: column(line, extensions, -1),
		})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading the languages: %w", err)
	}
	return table, nil
}

// pkg is the Go package of a language, the source of its grammar, and the
// group of the language on the page of the languages.
type pkg struct {
	path, source, group string
}

// The groups of the languages.
const (
	programming = "Programming languages"
	sqlGroup    = "SQL"
	query       = "Other query languages"
	markup      = "Markup and templates"
)

// xo is the source of a grammar that xo writes in the repository of transit.
const xo = "https://github.com/xo/transit"

// packages maps a language of the command to its package. The command does
// not export its table, so it is here, and TestPackages fails when the
// command has a language that this table does not have (W1).
var packages = map[string]pkg{
	"bash":       {"github.com/xo/transit/grammars/bash", "https://github.com/tree-sitter/tree-sitter-bash", programming},
	"c":          {"github.com/xo/transit/grammars/c", "https://github.com/tree-sitter/tree-sitter-c", programming},
	"clickhouse": {"github.com/xo/transit/grammars/clickhouse", xo, sqlGroup},
	"cpp":        {"github.com/xo/transit/grammars/cpp", "https://github.com/tree-sitter/tree-sitter-cpp", programming},
	"cql":        {"github.com/xo/transit/grammars/cql", "https://github.com/shotover/tree-sitter-cql", sqlGroup},
	"cypher":     {"github.com/xo/transit/grammars/neo4j", "https://github.com/taekwombo/tree-sitter-cypher", query},
	"duckdb":     {"github.com/xo/transit/grammars/duckdb", xo, sqlGroup},
	"ejs":        {"github.com/xo/transit/grammars/embeddedtemplate", "https://github.com/tree-sitter/tree-sitter-embedded-template", markup},
	"erb":        {"github.com/xo/transit/grammars/embeddedtemplate", "https://github.com/tree-sitter/tree-sitter-embedded-template", markup},
	"go":         {"github.com/xo/transit/grammars/go", "https://github.com/tree-sitter/tree-sitter-go", programming},
	"graphql":    {"github.com/xo/transit/grammars/graphql", "https://github.com/bkegley/tree-sitter-graphql", query},
	"html":       {"github.com/xo/transit/grammars/html", "https://github.com/tree-sitter/tree-sitter-html", markup},
	"java":       {"github.com/xo/transit/grammars/java", "https://github.com/tree-sitter/tree-sitter-java", programming},
	"javascript": {"github.com/xo/transit/grammars/javascript", "https://github.com/tree-sitter/tree-sitter-javascript", programming},
	"jsdoc":      {"github.com/xo/transit/grammars/jsdoc", "https://github.com/tree-sitter/tree-sitter-jsdoc", markup},
	"json":       {"github.com/xo/transit/grammars/json", "https://github.com/tree-sitter/tree-sitter-json", markup},
	"mysql":      {"github.com/xo/transit/grammars/mysql", xo, sqlGroup},
	"oracle":     {"github.com/xo/transit/grammars/oracle", xo, sqlGroup},
	"php":        {"github.com/xo/transit/grammars/php/php", "https://github.com/tree-sitter/tree-sitter-php", programming},
	"php_only":   {"github.com/xo/transit/grammars/php/phponly", "https://github.com/tree-sitter/tree-sitter-php", programming},
	"plpgsql":    {"github.com/xo/transit/grammars/postgres/plpgsql", xo, sqlGroup},
	"postgres":   {"github.com/xo/transit/grammars/postgres/postgres", xo, sqlGroup},
	"python":     {"github.com/xo/transit/grammars/python", "https://github.com/tree-sitter/tree-sitter-python", programming},
	"ruby":       {"github.com/xo/transit/grammars/ruby", "https://github.com/tree-sitter/tree-sitter-ruby", programming},
	"rust":       {"github.com/xo/transit/grammars/rust", "https://github.com/tree-sitter/tree-sitter-rust", programming},
	"sparql":     {"github.com/xo/transit/grammars/sparql", "https://github.com/GordianDziwis/tree-sitter-sparql", query},
	"sql":        {"github.com/xo/transit/grammars/sql", xo, sqlGroup},
	"sqlite3":    {"github.com/xo/transit/grammars/sqlite3", xo, sqlGroup},
	"sqlserver":  {"github.com/xo/transit/grammars/sqlserver", xo, sqlGroup},
	"surrealql":  {"github.com/xo/transit/grammars/surrealdb", "https://github.com/surrealdb/surrealql-tree-sitter", query},
	"trino":      {"github.com/xo/transit/grammars/trino", xo, sqlGroup},
	"tsx":        {"github.com/xo/transit/grammars/typescript/tsx", "https://github.com/tree-sitter/tree-sitter-typescript", programming},
	"typescript": {"github.com/xo/transit/grammars/typescript/typescript", "https://github.com/tree-sitter/tree-sitter-typescript", programming},
	"usql":       {"github.com/xo/transit/grammars/usql", xo, sqlGroup},
	"yql":        {"github.com/xo/transit/grammars/ydb", "https://github.com/udovin/tree-sitter-yql", query},
}

// writeJSON writes v to file as indented JSON.
func writeJSON(file string, v any) error {
	buf, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", file, err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("making the directory of %s: %w", file, err)
	}
	if err := os.WriteFile(file, append(buf, '\n'), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", file, err)
	}
	return nil
}

// replaceDir removes dir, so that no image of an old run stays, and makes it
// again.
func replaceDir(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("removing %s: %w", dir, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("making %s: %w", dir, err)
	}
	return nil
}
