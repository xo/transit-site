package main

import (
	"maps"
	"slices"
	"testing"
)

func TestParseLanguages(t *testing.T) {
	t.Parallel()
	out := []byte(`[
  {"name": "erb", "aliases": ["html+erb"], "extensions": [".erb"], "filenames": [".erb", "Erbfile"], "interpreters": [], "package": "example.com/a", "source": "https://example.com/b"},
  {"name": "go", "aliases": [], "extensions": [], "filenames": [], "interpreters": [], "package": "example.com/c", "source": "https://example.com/d"}
]`)
	got, err := parseLanguages(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []Language{
		{Name: "erb", Aliases: []string{"html+erb"}, Extensions: []string{".erb", "Erbfile"}, Package: "example.com/a", Source: "https://example.com/b"},
		{Name: "go", Aliases: []string{}, Extensions: []string{}, Package: "example.com/c", Source: "https://example.com/d"},
	}
	equal := func(a, b Language) bool {
		return a.Name == b.Name && a.Package == b.Package && a.Source == b.Source &&
			slices.Equal(a.Aliases, b.Aliases) && slices.Equal(a.Extensions, b.Extensions)
	}
	if !slices.EqualFunc(got, want, equal) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for _, bad := range []string{"NAME ALIASES", "[]", `[{"name": "go"}]`} {
		if _, err := parseLanguages([]byte(bad)); err == nil {
			t.Errorf("%s: got no error", bad)
		}
	}
}

// TestGroups checks that the table of groups has each language of the command
// of go.mod, and no other.
func TestGroups(t *testing.T) {
	t.Parallel()
	table, err := languages(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range table {
		names = append(names, l.Name)
	}
	slices.Sort(names)
	if keys := slices.Sorted(maps.Keys(groups)); !slices.Equal(names, keys) {
		t.Errorf("the command has the languages\n%q\nand the table has\n%q", names, keys)
	}
}
