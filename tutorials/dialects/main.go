// Command dialects splits a script of Oracle into its statements with the
// usql grammar and the options of the dialect.
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/usql"
)

const script = `CREATE PROCEDURE add_row (a IN NUMBER) IS
BEGIN
  INSERT INTO t VALUES (a);
  COMMIT;
END;
BEGIN add_row(1); END;
SELECT * FROM t;
`

func main() {
	for _, d := range []struct {
		name     string
		language *transit.Language
	}{
		// The default language ends a statement at each semicolon.
		{"default", usql.Language()},
		// The options of Oracle keep a procedure and an anonymous block in
		// one statement.
		{"oracle", usql.LanguageFor(usql.Options{BlockComments: true, BeginEndBlocks: true, AnonymousBlocks: true, DashComments: true})},
	} {
		parser := transit.NewParser()
		if err := parser.SetLanguage(d.language); err != nil {
			log.Fatal(err)
		}
		tree, err := parser.Parse(context.Background(), []byte(script), nil)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s:\n", d.name)
		for n := range tree.RootNode().NamedChildren() {
			if n.Kind() != "statement" {
				continue
			}
			first, _, _ := bytes.Cut([]byte(n.Text([]byte(script))), []byte("\n"))
			fmt.Printf("  line %d: %s\n", n.StartPoint().Row+1, first)
		}
	}
}
