---
title: Query a tree
description: "Find nodes in a syntax tree with a tree-sitter query in Go: patterns, captures and the predicate #eq?."
sidebar:
  order: 2
---

A query is a list of patterns in the query language of tree-sitter. Each
pattern matches a shape of nodes, and a name after `@` captures the node of the
pattern before it. A predicate such as `#eq?` keeps a match only when its
capture has a text. This program finds the functions and the methods of a Go
file, and the calls to `fmt.Println`.

::program{name="query"}

`Matches` gives the matches of the query, and it checks the predicates. The
predicates of upstream work: `#eq?`, `#not-eq?`, `#match?`, `#not-match?`,
`#any-of?`, `#any-eq?` and the others, and the directive `#set!`.

A program compiles a query once with `NewQuery` and shares it, because a query
costs more to compile than to run. `Captures` gives the captures in the order
of the text, which a highlighter needs. [Highlight code](/tutorials/highlight/)
uses it.
