// Command complete lists what can come at the end of a text of JSON that is
// not finished, as a completion does.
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
	src := []byte(`{"a": 1, "b": `)
	language := json.Language()
	parser := transit.NewParser()
	if err := parser.SetLanguage(language); err != nil {
		log.Fatal(err)
	}

	// StatesAt gives the parse states at a byte offset, before the parser
	// recovers from the error of the text that is not finished.
	states, err := parser.StatesAt(context.Background(), src, len(src), nil)
	if err != nil {
		log.Fatal(err)
	}

	// The lookahead iterator of a state gives the symbols that the parser
	// accepts in it: tokens, such as {, and kinds of node, such as string.
	var tokens, nodes []string
	for _, state := range states {
		it, ok := language.LookaheadIterator(state)
		if !ok {
			continue
		}
		for sym := range it.Symbols() {
			name := language.SymbolName(sym)
			switch language.SymbolType(sym) {
			case transit.SymbolAnonymous:
				if !slices.Contains(tokens, name) {
					tokens = append(tokens, name)
				}
			case transit.SymbolRegular:
				if !slices.Contains(nodes, name) {
					nodes = append(nodes, name)
				}
			}
		}
	}
	fmt.Println("after:", string(src))
	fmt.Println("tokens:", tokens)
	fmt.Println("nodes: ", nodes)
}
