package main

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestLines(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.lines(context.Background(), "go", []byte("// a\nfunc f() string { return \"<b>\" }"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`<span style="color:#5c6370;font-style:italic">// a</span>`,
		`<span style="color:#c678dd">func</span> f() <span style="color:#e5c07b">string</span> { <span style="color:#c678dd">return</span> <span style="color:#98c379">&#34;&lt;b&gt;&#34;</span> }`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestLinesOfShellAndJSON(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		language string
		src      string
		want     string
	}{
		{"sh", "transit --version # x", `<span style="color:#61afef">transit</span> <span style="color:#61afef">--version</span> <span style="color:#5c6370;font-style:italic"># x</span>`},
		{"json", `{"a": [1, null]}`, `{<span style="color:#98c379">&#34;a&#34;</span>: [<span style="color:#d19a66">1</span>, <span style="color:#d19a66">null</span>]}`},
	} {
		got, err := h.lines(context.Background(), test.language, []byte(test.src))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{test.want}; !slices.Equal(got, want) {
			t.Errorf("%s %q: got\n%q\nwant\n%q", test.language, test.src, got, want)
		}
	}
}

// TestLinesOfInjection checks that the body of a function in PL/Python has
// the colors of python, and not the color of a string of SQL.
func TestLinesOfInjection(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	src := "CREATE FUNCTION f() RETURNS int AS $$\nreturn 1\n$$ LANGUAGE plpython3u;"
	got, err := h.lines(context.Background(), "sql", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d lines, want 3: %q", len(got), got)
	}
	if !strings.Contains(got[1], `<span style="color:#c678dd">return</span>`) {
		t.Errorf("the body is not colored as python: %q", got[1])
	}
}

func TestLinesOfAnotherLanguage(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.lines(context.Background(), "yaml", []byte("a: 1")); err == nil {
		t.Error("lines colored yaml, which has no grammar")
	}
}

func TestKey(t *testing.T) {
	// src/lib/highlight.test.mjs checks the same key.
	if got, want := Key("sql", "select 1;"), "sql:354b7196c9ba5fb4b21cf615bb6ec4cd5c07503c34229feef033fc081a8c03f4"; got != want {
		t.Errorf("Key = %s, want %s", got, want)
	}
}
