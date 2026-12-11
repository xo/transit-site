---
title: Your first program
description: Parse a text of JSON with transit and print its syntax tree, in a complete Go program.
sidebar:
  order: 2
---

This program parses a text of JSON and prints its syntax tree. It shows the
three steps of every program of transit:

1. Make a parser with `transit.NewParser`, and give it a language with
   `SetLanguage`. The language comes from a grammar package, such as
   `json.Language()`.
2. Parse the text with `Parse`. The last argument is an old tree to reuse
   after an edit, and a first parse has none.
3. Read the tree from its root node.

::program{name="parse"}

A node prints as an S-expression, as the command `tree-sitter parse` prints it.
A name before a colon, such as `key:`, is a field of the grammar.

A text with a syntax error still gives a tree. `Node.HasError` says that the
tree holds an `ERROR` or a `MISSING` node.

## Next

- [Walk a tree](/tutorials/walk/) reads the fields and the children of a node.
- [Query a tree](/tutorials/query/) finds nodes with a pattern.
- [Highlight code](/tutorials/highlight/) colors code for a terminal.
