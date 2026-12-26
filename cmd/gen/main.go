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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

// languages returns the languages that transit languages --json prints, in its
// order, with the group and the code sample of each one.
func languages(ctx context.Context) ([]Language, error) {
	out, err := transit(ctx, "languages", "--json")
	if err != nil {
		return nil, err
	}
	table, err := parseLanguages(out)
	if err != nil {
		return nil, err
	}
	for i, l := range table {
		group, ok := groups[l.Name]
		if !ok {
			return nil, fmt.Errorf("the command has the language %s, and cmd/gen has no group for it: add it to groups", l.Name)
		}
		sample, ok := samples.Get(l.Name)
		if !ok {
			return nil, fmt.Errorf("the package samples has no sample of %s", l.Name)
		}
		table[i].Group, table[i].Sample = group, string(sample)
	}
	return table, nil
}

// parseLanguages reads the JSON array that transit languages --json prints.
// Each language must have a name, a package and a source. The page shows the
// file names of a language, such as Makefile, after its file extensions.
func parseLanguages(out []byte) ([]Language, error) {
	var printed []struct {
		Language
		Filenames []string `json:"filenames"`
	}
	if err := json.Unmarshal(out, &printed); err != nil {
		return nil, fmt.Errorf("reading the languages: %w", err)
	}
	if len(printed) == 0 {
		return nil, errors.New("transit languages --json printed no language")
	}
	table := make([]Language, 0, len(printed))
	for i, l := range printed {
		if l.Name == "" || l.Package == "" || l.Source == "" {
			return nil, fmt.Errorf("language %d (%q) has no name, package or source", i, l.Name)
		}
		for _, name := range l.Filenames {
			if !slices.Contains(l.Extensions, name) {
				l.Extensions = append(l.Extensions, name)
			}
		}
		table = append(table, l.Language)
	}
	return table, nil
}

// The groups of the languages.
const (
	programming = "Programming languages"
	sqlGroup    = "SQL"
	query       = "Other query languages"
	markup      = "Markup and templates"
	data        = "Data and configuration"
)

// groups maps a language of the command to its group. The command prints the
// package and the source of a language, but it has no groups. TestGroups fails
// when the command has a language that this table does not have.
var groups = map[string]string{
	"abap":         programming,
	"actionscript": programming,
	"ada":          programming,
	"agda":         programming,
	"antlr":        data,
	"apacheconf":   data,
	"apex":         programming,
	"applescript":  programming,
	"asciidoc":     markup,
	"asm":          programming,
	"astro":        markup,
	"autohotkey":   programming,
	"awk":          programming,
	"batchfile":    programming,
	"bibtex":       data,
	"bicep":        data,
	"blade":        markup,
	"c":            programming,
	"capnp":        data,
	"clickhouse":   sqlGroup,
	"clojure":      programming,
	"cmake":        programming,
	"cobol":        programming,
	"coffeescript": programming,
	"commonlisp":   programming,
	"cpp":          programming,
	"cql":          sqlGroup,
	"crystal":      programming,
	"csharp":       programming,
	"css":          markup,
	"csv":          data,
	"cuda":         programming,
	"cue":          data,
	"cypher":       query,
	"d":            programming,
	"dart":         programming,
	"diff":         data,
	"dockerfile":   programming,
	"dot":          markup,
	"dotenv":       data,
	"duckdb":       sqlGroup,
	"ebnf":         data,
	"ejs":          markup,
	"elisp":        programming,
	"elixir":       programming,
	"elm":          programming,
	"erb":          markup,
	"erlang":       programming,
	"fennel":       programming,
	"fish":         programming,
	"forth":        programming,
	"fortran":      programming,
	"freemarker":   markup,
	"fsharp":       programming,
	"gas":          programming,
	"gdscript":     programming,
	"gherkin":      markup,
	"gitconfig":    data,
	"gitignore":    data,
	"gleam":        programming,
	"glsl":         programming,
	"go":           programming,
	"gotemplate":   markup,
	"graphql":      query,
	"groovy":       programming,
	"hack":         programming,
	"haml":         markup,
	"handlebars":   markup,
	"hare":         programming,
	"haskell":      programming,
	"haxe":         programming,
	"hcl":          data,
	"heex":         markup,
	"helm":         markup,
	"hlsl":         programming,
	"html":         markup,
	"http":         data,
	"idris":        programming,
	"ini":          data,
	"java":         programming,
	"javascript":   programming,
	"jinja":        markup,
	"jq":           query,
	"json":         data,
	"jsonnet":      data,
	"jsp":          markup,
	"julia":        programming,
	"just":         programming,
	"kdl":          data,
	"kotlin":       programming,
	"lean":         programming,
	"less":         markup,
	"linkerscript": programming,
	"liquid":       markup,
	"llvm":         programming,
	"lua":          programming,
	"luau":         programming,
	"makefile":     programming,
	"markdown":     markup,
	"matlab":       programming,
	"mdx":          markup,
	"mermaid":      markup,
	"meson":        programming,
	"metal":        programming,
	"mojo":         programming,
	"mustache":     markup,
	"mysql":        sqlGroup,
	"nextflow":     programming,
	"nginx":        data,
	"nim":          programming,
	"ninja":        programming,
	"nix":          programming,
	"nushell":      programming,
	"objc":         programming,
	"ocaml":        programming,
	"odin":         programming,
	"opencl":       programming,
	"openscad":     programming,
	"oracle":       sqlGroup,
	"org":          markup,
	"pascal":       programming,
	"perl":         programming,
	"php":          programming,
	"plantuml":     markup,
	"plpgsql":      sqlGroup,
	"po":           data,
	"pod":          markup,
	"postgres":     sqlGroup,
	"powershell":   programming,
	"prisma":       data,
	"prolog":       programming,
	"properties":   data,
	"protobuf":     data,
	"pug":          markup,
	"puppet":       programming,
	"purescript":   programming,
	"python":       programming,
	"r":            programming,
	"raku":         programming,
	"razor":        markup,
	"regex":        query,
	"rego":         programming,
	"rescript":     programming,
	"rocq":         programming,
	"roff":         markup,
	"rst":          markup,
	"ruby":         programming,
	"rust":         programming,
	"sas":          programming,
	"sass":         markup,
	"scala":        programming,
	"scheme":       programming,
	"scss":         markup,
	"shell":        programming,
	"shellsession": programming,
	"slim":         markup,
	"smalltalk":    programming,
	"smarty":       markup,
	"solidity":     programming,
	"sparql":       query,
	"sql":          sqlGroup,
	"sqlite3":      sqlGroup,
	"sqlserver":    sqlGroup,
	"standardml":   programming,
	"starlark":     programming,
	"stylus":       markup,
	"surrealql":    query,
	"svelte":       markup,
	"swift":        programming,
	"tcl":          programming,
	"tex":          markup,
	"textile":      markup,
	"thrift":       data,
	"tla":          programming,
	"toml":         data,
	"trino":        sqlGroup,
	"twig":         markup,
	"typescript":   programming,
	"typst":        markup,
	"usql":         sqlGroup,
	"v":            programming,
	"vala":         programming,
	"vba":          programming,
	"vbnet":        programming,
	"vbscript":     programming,
	"velocity":     markup,
	"verilog":      programming,
	"vhdl":         programming,
	"vimscript":    programming,
	"vue":          markup,
	"webassembly":  programming,
	"wgsl":         programming,
	"wikitext":     markup,
	"wolfram":      programming,
	"xml":          markup,
	"yaml":         data,
	"yql":          query,
	"zig":          programming,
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
