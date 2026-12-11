---
title: Compatibility with tree-sitter
description: Which commit of upstream tree-sitter transit matches, what it ports, where it differs, and the API that it adds.
sidebar:
  order: 5
---

transit is a port of tree-sitter, file by file and function by function, and
it has the same behavior. A difference from upstream is a decision of the
maintainers of transit, and each one is written down in
[the repository](https://github.com/xo/transit/tree/master/docs/decisions).

## The version of upstream

transit 0.8.2 matches upstream tree-sitter at commit
[`7f893020`](https://github.com/tree-sitter/tree-sitter/commit/7f8930203e9ae88da94d33b53cb4946d0fa1181a),
which is tree-sitter 0.28.0. The file `upstream.txt` of the repository names
the commit, and transit ports the commits of upstream in order.

## What transit ports

- The C runtime of `lib/src`: the language, the lexer, the subtree, the stack,
  the parser, the tree, the node, the tree cursor and the query engine.
- The Rust generator of `crates/generate`, with a backend that writes C, which
  writes the same files as upstream for each grammar of its test set, and a
  backend that writes Go.
- The predicates of the queries, as the Rust binding evaluates them.
- The injections of `crates/highlight`, in the package `inject`.
- The tests of upstream, which run against the port.

## Where it differs

1. For a `grammar.json` that is not valid JSON, the generator gives the error
   text of `encoding/json` of Go.
2. Two nodes compare with `==`, which also compares their positions.
   `Node.Equal` compares them as `ts_node_eq` does.
3. The Go backend stops with an error for a large character set of surrogates
   only, where the C code of upstream reads past its array.

transit does not evaluate the predicates of Neovim, and upstream does not
either.

## What transit adds

1. `Parser.StatesAt` gives the parse states at a byte offset, before the parser
   recovers from an error. See [Complete at a cursor](/tutorials/complete/).
2. `NodeType`, `FieldInfo` and `NodeKind` give `node-types.json` in Go, as the
   function `NodeTypes` of a grammar package returns it.
3. `inject.WithReplacer` replaces the text of nodes before a layer is parsed.
4. `inject.Layer.Text` and `inject.Layer.StatesAt` give the text that a layer
   parses and the parse states of the layer at an offset.
5. `inject.WithOffset` reads the directive `#offset!` of an injection query, as
   Neovim does.
