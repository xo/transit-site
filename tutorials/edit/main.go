// Command edit changes a text, parses it again with the old tree, and prints
// the ranges whose syntax changed.
package main

import (
	"context"
	"fmt"
	"log"
	"slices"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/json"
)

func main() {
	ctx := context.Background()
	src := []byte(`[1, 2]`)
	parser := transit.NewParser()
	if err := parser.SetLanguage(json.Language()); err != nil {
		log.Fatal(err)
	}
	tree, err := parser.Parse(ctx, src, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("before:", tree.RootNode())

	// Insert `, "three"` at byte 5, before the ].
	insert := []byte(`, "three"`)
	newSrc := slices.Concat(src[:5], insert, src[5:])

	// Tell the old tree about the edit, in bytes and in rows and columns.
	tree.Edit(transit.InputEdit{
		StartByte:   5,
		OldEndByte:  5,
		NewEndByte:  5 + len(insert),
		StartPoint:  transit.Point{Row: 0, Column: 5},
		OldEndPoint: transit.Point{Row: 0, Column: 5},
		NewEndPoint: transit.Point{Row: 0, Column: 5 + len(insert)},
	})

	// Parse the new text with the old tree. The parser reuses the parts of
	// the old tree that the edit did not change.
	newTree, err := parser.Parse(ctx, newSrc, tree)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("after: ", newTree.RootNode())

	// A highlighter colors only the ranges whose syntax changed.
	for _, r := range tree.ChangedRanges(newTree) {
		fmt.Printf("changed: bytes %d to %d %q\n", r.StartByte, r.EndByte, newSrc[r.StartByte:r.EndByte])
	}
}
