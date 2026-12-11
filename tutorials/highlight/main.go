// Command highlight writes Go code to a terminal in the colors of the style
// onedark, with 24-bit colors. It reads the file that its argument names, or
// a short sample with no argument.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/xo/transit"
	golang "github.com/xo/transit/grammars/go"
	"github.com/xo/transit/styles"
)

const sample = `// Area returns the area of a circle.
func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}
`

func main() {
	src := []byte(sample)
	if len(os.Args) > 1 {
		var err error
		if src, err = os.ReadFile(os.Args[1]); err != nil {
			log.Fatal(err)
		}
	}
	parser := transit.NewParser()
	if err := parser.SetLanguage(golang.Language()); err != nil {
		log.Fatal(err)
	}
	tree, err := parser.Parse(context.Background(), src, nil)
	if err != nil {
		log.Fatal(err)
	}

	// The highlight query of the grammar gives a capture name, such as
	// keyword or string, to each node that it matches.
	text, err := golang.Queries.ReadFile("queries/highlights.scm")
	if err != nil {
		log.Fatal(err)
	}
	query, err := transit.NewQuery(golang.Language(), string(text))
	if err != nil {
		log.Fatal(err)
	}
	// A style gives a color to each capture name.
	style, ok := styles.Get("onedark")
	if !ok {
		log.Fatal("no style onedark")
	}
	names := query.CaptureNames()

	// Captures gives the captures in the order of the text. The first
	// capture of a node gives its color, and the text between the captures
	// has no color.
	var b strings.Builder
	end := 0
	cursor := transit.NewQueryCursor()
	for m, i := range cursor.Captures(context.Background(), query, tree.RootNode(), src) {
		n := m.Captures[i].Node
		if n.StartByte() < end {
			continue
		}
		b.Write(src[end:n.StartByte()])
		if fg := style.Lookup(names[m.Captures[i].Index]).Fg; fg.IsSet() {
			r, g, bl := fg.RGB()
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, bl, n.Text(src))
		} else {
			b.WriteString(n.Text(src))
		}
		end = n.EndByte()
	}
	b.Write(src[end:])
	fmt.Print(b.String())
}
