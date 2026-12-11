// Command walk reads the fields of the nodes of a tree, and walks the tree
// with a cursor.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/json"
)

func main() {
	src := []byte(`{"id": 7, "tags": ["go", "parser"], "draft": false}`)
	parser := transit.NewParser()
	if err := parser.SetLanguage(json.Language()); err != nil {
		log.Fatal(err)
	}
	tree, err := parser.Parse(context.Background(), src, nil)
	if err != nil {
		log.Fatal(err)
	}

	// The grammar names the children of a pair: key and value.
	object, _ := tree.RootNode().NamedChild(0)
	for pair := range object.NamedChildren() {
		key, _ := pair.ChildByFieldName("key")
		value, _ := pair.ChildByFieldName("value")
		fmt.Printf("%s = %s (%s)\n", key.Text(src), value.Text(src), value.Kind())
	}
	fmt.Println()

	// A cursor walks every node of the tree, depth first. It is faster than
	// Node.Child for a walk of many nodes.
	cursor := tree.Walk()
	for {
		if n := cursor.Node(); n.IsNamed() {
			field := cursor.FieldName()
			if field != "" {
				field += ": "
			}
			fmt.Printf("%*s%s%s %q\n", 2*cursor.Depth(), "", field, n.Kind(), n.Text(src))
		}
		if cursor.GotoFirstChild() {
			continue
		}
		for !cursor.GotoNextSibling() {
			if !cursor.GotoParent() {
				return
			}
		}
	}
}
