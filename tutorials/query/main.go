// Command query finds the functions and the methods of a Go file with a
// query, and the calls to fmt.Println with a predicate.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/transit"
	golang "github.com/xo/transit/grammars/go"
)

const src = `package shapes

import "fmt"

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return 3.14159 * c.R * c.R }

func Describe(c Circle) {
	fmt.Println("area", c.Area())
	fmt.Printf("radius %v\n", c.R)
}
`

// A query is a list of patterns. A name after @ captures the node of the
// pattern before it. #eq? keeps a match only when its capture has the text.
const patterns = `
(function_declaration name: (identifier) @function)
(method_declaration
  receiver: (parameter_list (parameter_declaration type: (type_identifier) @receiver))
  name: (field_identifier) @method)
((call_expression
   function: (selector_expression
     operand: (identifier) @package
     field: (field_identifier) @name)) @println
 (#eq? @package "fmt")
 (#eq? @name "Println"))
`

func main() {
	parser := transit.NewParser()
	if err := parser.SetLanguage(golang.Language()); err != nil {
		log.Fatal(err)
	}
	tree, err := parser.Parse(context.Background(), []byte(src), nil)
	if err != nil {
		log.Fatal(err)
	}

	// Compile a query once, and share it. It costs more to compile than to
	// run.
	query, err := transit.NewQuery(golang.Language(), patterns)
	if err != nil {
		log.Fatal(err)
	}
	names := query.CaptureNames()

	// Matches runs the query and checks the predicates.
	cursor := transit.NewQueryCursor()
	for m := range cursor.Matches(context.Background(), query, tree.RootNode(), []byte(src)) {
		fmt.Printf("pattern %d:", m.PatternIndex)
		for _, c := range m.Captures {
			fmt.Printf(" @%s=%q", names[c.Index], c.Node.Text([]byte(src)))
		}
		fmt.Printf(" (line %d)\n", m.Captures[0].Node.StartPoint().Row+1)
	}
}
