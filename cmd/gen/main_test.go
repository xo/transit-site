package main

import (
	"maps"
	"slices"
	"testing"
)

func TestParseLanguages(t *testing.T) {
	t.Parallel()
	out := []byte("NAME   ALIASES   EXTENSIONS\n" +
		"bash   sh shell  .sh .bash\n" +
		"jsdoc\n" +
		"go     golang    .go\n")
	got, err := parseLanguages(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []Language{
		{Name: "bash", Aliases: []string{"sh", "shell"}, Extensions: []string{".sh", ".bash"}},
		{Name: "jsdoc", Aliases: []string{}, Extensions: []string{}},
		{Name: "go", Aliases: []string{"golang"}, Extensions: []string{".go"}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d languages, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Name != want[i].Name || !slices.Equal(got[i].Aliases, want[i].Aliases) ||
			!slices.Equal(got[i].Extensions, want[i].Extensions) {
			t.Errorf("language %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	if _, err := parseLanguages([]byte("LANGUAGE\n")); err == nil {
		t.Error("a wrong header: got no error")
	}
}

// TestPackages checks that the table of packages has each language of the
// command of go.mod, and no other.
func TestPackages(t *testing.T) {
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
	if keys := slices.Sorted(maps.Keys(packages)); !slices.Equal(names, keys) {
		t.Errorf("the command has the languages\n%q\nand the table has\n%q", names, keys)
	}
}
