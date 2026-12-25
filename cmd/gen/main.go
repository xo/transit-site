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
	data        = "Data and configuration"
)

// xo is the source of a grammar that xo writes in the repository of transit.
const xo = "https://github.com/xo/transit"

// packages maps a language of the command to its package. The command does
// not export its table, so it is here, and TestPackages fails when the
// command has a language that this table does not have (W1).
var packages = map[string]pkg{
	"abap":         {"github.com/xo/transit/grammars/abap", xo, programming},
	"ada":          {"github.com/xo/transit/grammars/ada", xo, programming},
	"apex":         {"github.com/xo/transit/grammars/apex", xo, programming},
	"asciidoc":     {"github.com/xo/transit/grammars/asciidoc", xo, markup},
	"asm":          {"github.com/xo/transit/grammars/asm", xo, programming},
	"astro":        {"github.com/xo/transit/grammars/astro", xo, markup},
	"awk":          {"github.com/xo/transit/grammars/awk", xo, programming},
	"batchfile":    {"github.com/xo/transit/grammars/batchfile", xo, programming},
	"bibtex":       {"github.com/xo/transit/grammars/bibtex", xo, data},
	"bicep":        {"github.com/xo/transit/grammars/bicep", xo, data},
	"blade":        {"github.com/xo/transit/grammars/blade", xo, markup},
	"c":            {"github.com/xo/transit/grammars/clite", xo, programming},
	"clickhouse":   {"github.com/xo/transit/grammars/clickhouse", xo, sqlGroup},
	"clojure":      {"github.com/xo/transit/grammars/clojure", xo, programming},
	"cmake":        {"github.com/xo/transit/grammars/cmake", xo, programming},
	"cobol":        {"github.com/xo/transit/grammars/cobol", xo, programming},
	"coffeescript": {"github.com/xo/transit/grammars/coffeescript", xo, programming},
	"commonlisp":   {"github.com/xo/transit/grammars/commonlisp", xo, programming},
	"cpp":          {"github.com/xo/transit/grammars/cpplite", xo, programming},
	"cql":          {"github.com/xo/transit/grammars/cql", xo, sqlGroup},
	"crystal":      {"github.com/xo/transit/grammars/crystal", xo, programming},
	"csharp":       {"github.com/xo/transit/grammars/csharp", xo, programming},
	"css":          {"github.com/xo/transit/grammars/css", xo, markup},
	"csv":          {"github.com/xo/transit/grammars/csv", xo, data},
	"cuda":         {"github.com/xo/transit/grammars/cuda", xo, programming},
	"cue":          {"github.com/xo/transit/grammars/cue", xo, data},
	"cypher":       {"github.com/xo/transit/grammars/neo4j", xo, query},
	"d":            {"github.com/xo/transit/grammars/d", xo, programming},
	"dart":         {"github.com/xo/transit/grammars/dart", xo, programming},
	"diff":         {"github.com/xo/transit/grammars/diff", xo, data},
	"dockerfile":   {"github.com/xo/transit/grammars/dockerfile", xo, programming},
	"dot":          {"github.com/xo/transit/grammars/dot", xo, markup},
	"dotenv":       {"github.com/xo/transit/grammars/dotenv", xo, data},
	"duckdb":       {"github.com/xo/transit/grammars/duckdb", xo, sqlGroup},
	"ejs":          {"github.com/xo/transit/grammars/embeddedtemplate", "https://github.com/tree-sitter/tree-sitter-embedded-template", markup},
	"elisp":        {"github.com/xo/transit/grammars/elisp", xo, programming},
	"elixir":       {"github.com/xo/transit/grammars/elixir", xo, programming},
	"elm":          {"github.com/xo/transit/grammars/elm", xo, programming},
	"erb":          {"github.com/xo/transit/grammars/embeddedtemplate", "https://github.com/tree-sitter/tree-sitter-embedded-template", markup},
	"erlang":       {"github.com/xo/transit/grammars/erlang", xo, programming},
	"fish":         {"github.com/xo/transit/grammars/fish", xo, programming},
	"fortran":      {"github.com/xo/transit/grammars/fortran", xo, programming},
	"fsharp":       {"github.com/xo/transit/grammars/fsharp", xo, programming},
	"gdscript":     {"github.com/xo/transit/grammars/gdscript", xo, programming},
	"gherkin":      {"github.com/xo/transit/grammars/gherkin", xo, markup},
	"gitconfig":    {"github.com/xo/transit/grammars/gitconfig", xo, data},
	"gitignore":    {"github.com/xo/transit/grammars/gitignore", xo, data},
	"gleam":        {"github.com/xo/transit/grammars/gleam", xo, programming},
	"glsl":         {"github.com/xo/transit/grammars/glsl", xo, programming},
	"go":           {"github.com/xo/transit/grammars/golite", xo, programming},
	"graphql":      {"github.com/xo/transit/grammars/graphqllite", xo, query},
	"groovy":       {"github.com/xo/transit/grammars/groovy", xo, programming},
	"haml":         {"github.com/xo/transit/grammars/haml", xo, markup},
	"handlebars":   {"github.com/xo/transit/grammars/handlebars", xo, markup},
	"haskell":      {"github.com/xo/transit/grammars/haskell", xo, programming},
	"haxe":         {"github.com/xo/transit/grammars/haxe", xo, programming},
	"hcl":          {"github.com/xo/transit/grammars/hcl", xo, data},
	"hlsl":         {"github.com/xo/transit/grammars/hlsl", xo, programming},
	"html":         {"github.com/xo/transit/grammars/htmllite", xo, markup},
	"http":         {"github.com/xo/transit/grammars/http", xo, data},
	"ini":          {"github.com/xo/transit/grammars/ini", xo, data},
	"java":         {"github.com/xo/transit/grammars/javalite", xo, programming},
	"javascript":   {"github.com/xo/transit/grammars/javascriptlite", xo, programming},
	"jinja":        {"github.com/xo/transit/grammars/jinja", xo, markup},
	"json":         {"github.com/xo/transit/grammars/jsonlite", xo, data},
	"jsonnet":      {"github.com/xo/transit/grammars/jsonnet", xo, data},
	"julia":        {"github.com/xo/transit/grammars/julia", xo, programming},
	"just":         {"github.com/xo/transit/grammars/just", xo, programming},
	"kdl":          {"github.com/xo/transit/grammars/kdl", xo, data},
	"kotlin":       {"github.com/xo/transit/grammars/kotlin", xo, programming},
	"less":         {"github.com/xo/transit/grammars/less", xo, markup},
	"liquid":       {"github.com/xo/transit/grammars/liquid", xo, markup},
	"lua":          {"github.com/xo/transit/grammars/lua", xo, programming},
	"makefile":     {"github.com/xo/transit/grammars/makefile", xo, programming},
	"markdown":     {"github.com/xo/transit/grammars/markdown", xo, markup},
	"matlab":       {"github.com/xo/transit/grammars/matlab", xo, programming},
	"mdx":          {"github.com/xo/transit/grammars/mdx", xo, markup},
	"mermaid":      {"github.com/xo/transit/grammars/mermaid", xo, markup},
	"meson":        {"github.com/xo/transit/grammars/meson", xo, programming},
	"metal":        {"github.com/xo/transit/grammars/metal", xo, programming},
	"mustache":     {"github.com/xo/transit/grammars/mustache", xo, markup},
	"mysql":        {"github.com/xo/transit/grammars/mysql", xo, sqlGroup},
	"nextflow":     {"github.com/xo/transit/grammars/nextflow", xo, programming},
	"nginx":        {"github.com/xo/transit/grammars/nginx", xo, data},
	"nim":          {"github.com/xo/transit/grammars/nim", xo, programming},
	"ninja":        {"github.com/xo/transit/grammars/ninja", xo, programming},
	"nix":          {"github.com/xo/transit/grammars/nix", xo, programming},
	"nushell":      {"github.com/xo/transit/grammars/nushell", xo, programming},
	"objc":         {"github.com/xo/transit/grammars/objc", xo, programming},
	"ocaml":        {"github.com/xo/transit/grammars/ocaml", xo, programming},
	"odin":         {"github.com/xo/transit/grammars/odin", xo, programming},
	"oracle":       {"github.com/xo/transit/grammars/oracle", xo, sqlGroup},
	"org":          {"github.com/xo/transit/grammars/org", xo, markup},
	"pascal":       {"github.com/xo/transit/grammars/pascal", xo, programming},
	"perl":         {"github.com/xo/transit/grammars/perl", xo, programming},
	"php":          {"github.com/xo/transit/grammars/phplite", xo, programming},
	"plantuml":     {"github.com/xo/transit/grammars/plantuml", xo, markup},
	"plpgsql":      {"github.com/xo/transit/grammars/postgres/plpgsql", xo, sqlGroup},
	"postgres":     {"github.com/xo/transit/grammars/postgres/postgres", xo, sqlGroup},
	"powershell":   {"github.com/xo/transit/grammars/powershell", xo, programming},
	"prisma":       {"github.com/xo/transit/grammars/prisma", xo, data},
	"prolog":       {"github.com/xo/transit/grammars/prolog", xo, programming},
	"properties":   {"github.com/xo/transit/grammars/properties", xo, data},
	"protobuf":     {"github.com/xo/transit/grammars/protobuf", xo, data},
	"pug":          {"github.com/xo/transit/grammars/pug", xo, markup},
	"puppet":       {"github.com/xo/transit/grammars/puppet", xo, programming},
	"purescript":   {"github.com/xo/transit/grammars/purescript", xo, programming},
	"python":       {"github.com/xo/transit/grammars/pythonlite", xo, programming},
	"r":            {"github.com/xo/transit/grammars/r", xo, programming},
	"raku":         {"github.com/xo/transit/grammars/raku", xo, programming},
	"razor":        {"github.com/xo/transit/grammars/razor", xo, markup},
	"regex":        {"github.com/xo/transit/grammars/regex", xo, query},
	"rego":         {"github.com/xo/transit/grammars/rego", xo, programming},
	"rescript":     {"github.com/xo/transit/grammars/rescript", xo, programming},
	"rst":          {"github.com/xo/transit/grammars/rst", xo, markup},
	"ruby":         {"github.com/xo/transit/grammars/rubylite", xo, programming},
	"rust":         {"github.com/xo/transit/grammars/rustlite", xo, programming},
	"sass":         {"github.com/xo/transit/grammars/sass", xo, markup},
	"scala":        {"github.com/xo/transit/grammars/scala", xo, programming},
	"scheme":       {"github.com/xo/transit/grammars/scheme", xo, programming},
	"scss":         {"github.com/xo/transit/grammars/scss", xo, markup},
	"shell":        {"github.com/xo/transit/grammars/shell", xo, programming},
	"shellsession": {"github.com/xo/transit/grammars/shellsession", xo, programming},
	"slim":         {"github.com/xo/transit/grammars/slim", xo, markup},
	"smarty":       {"github.com/xo/transit/grammars/smarty", xo, markup},
	"solidity":     {"github.com/xo/transit/grammars/solidity", xo, programming},
	"sparql":       {"github.com/xo/transit/grammars/sparql", "https://github.com/GordianDziwis/tree-sitter-sparql", query},
	"sql":          {"github.com/xo/transit/grammars/sql", xo, sqlGroup},
	"sqlite3":      {"github.com/xo/transit/grammars/sqlite3", xo, sqlGroup},
	"sqlserver":    {"github.com/xo/transit/grammars/sqlserver", xo, sqlGroup},
	"starlark":     {"github.com/xo/transit/grammars/starlark", xo, programming},
	"stylus":       {"github.com/xo/transit/grammars/stylus", xo, markup},
	"surrealql":    {"github.com/xo/transit/grammars/surrealdb", xo, query},
	"svelte":       {"github.com/xo/transit/grammars/svelte", xo, markup},
	"swift":        {"github.com/xo/transit/grammars/swift", xo, programming},
	"tcl":          {"github.com/xo/transit/grammars/tcl", xo, programming},
	"tex":          {"github.com/xo/transit/grammars/tex", xo, markup},
	"thrift":       {"github.com/xo/transit/grammars/thrift", xo, data},
	"toml":         {"github.com/xo/transit/grammars/toml", xo, data},
	"trino":        {"github.com/xo/transit/grammars/trino", xo, sqlGroup},
	"twig":         {"github.com/xo/transit/grammars/twig", xo, markup},
	"typescript":   {"github.com/xo/transit/grammars/typescriptlite", xo, programming},
	"typst":        {"github.com/xo/transit/grammars/typst", xo, markup},
	"usql":         {"github.com/xo/transit/grammars/usql", xo, sqlGroup},
	"v":            {"github.com/xo/transit/grammars/v", xo, programming},
	"vba":          {"github.com/xo/transit/grammars/vba", xo, programming},
	"vbnet":        {"github.com/xo/transit/grammars/vbnet", xo, programming},
	"verilog":      {"github.com/xo/transit/grammars/verilog", xo, programming},
	"vhdl":         {"github.com/xo/transit/grammars/vhdl", xo, programming},
	"vimscript":    {"github.com/xo/transit/grammars/vimscript", xo, programming},
	"vue":          {"github.com/xo/transit/grammars/vue", xo, markup},
	"webassembly":  {"github.com/xo/transit/grammars/webassembly", xo, programming},
	"wgsl":         {"github.com/xo/transit/grammars/wgsl", xo, programming},
	"xml":          {"github.com/xo/transit/grammars/xml", xo, markup},
	"yaml":         {"github.com/xo/transit/grammars/yaml", xo, data},
	"yql":          {"github.com/xo/transit/grammars/ydb", xo, query},
	"zig":          {"github.com/xo/transit/grammars/zig", xo, programming},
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
