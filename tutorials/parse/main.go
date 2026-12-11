// Command parse parses a text of JSON and prints its syntax tree.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/json"
)

func main() {
	src := []byte(`{"name": "transit", "tags": [1, 2]}`)

	// A parser parses the texts of one language at a time.
	parser := transit.NewParser()
	if err := parser.SetLanguage(json.Language()); err != nil {
		log.Fatal(err)
	}

	// Parse builds the tree. The last argument is an old tree to reuse, and
	// a first parse has none.
	tree, err := parser.Parse(context.Background(), src, nil)
	if err != nil {
		log.Fatal(err)
	}

	// A node prints as an S-expression, as tree-sitter prints it.
	root := tree.RootNode()
	fmt.Println(root)
	fmt.Printf("kind %s, bytes %d to %d, %d children, error %t\n",
		root.Kind(), root.StartByte(), root.EndByte(), root.ChildCount(), root.HasError())
}
