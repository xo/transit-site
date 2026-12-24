---
title: Questions
description: Answers to common questions about transit, tree-sitter in pure Go, such as cgo, the Go version, the size of a grammar, and how to add a language.
sidebar:
  order: 6
---

## Does transit use cgo or WebAssembly?

No. The runtime and the grammars are Go code. A program that imports transit
builds with `CGO_ENABLED=0` and cross-compiles with `GOOS` and `GOARCH`.

## Which Go version does it need?

Go 1.27.1 or later.

## Can I use a grammar that transit does not have?

Run `transit generate --backend go` on the `grammar.json` of the grammar. It
writes the parser as a Go package. If the grammar has an external scanner in
`scanner.c`, port the scanner to Go: the grammars of transit with a scanner show
how. To add a grammar to transit itself, open an issue in
[the repository](https://github.com/xo/transit/issues).

## How much does a grammar add to a binary?

It depends on the grammar. A grammar is a parse table and a lexer, and a large
grammar adds more. In a stripped binary for Linux on amd64, the MySQL grammar adds
about 0.3 MB, and the PostgreSQL grammar about 0.5 MB. Each grammar is a module of its own, so a program pays only for
the grammars that it imports.

## Does it read the queries of Neovim?

It reads the queries of tree-sitter, with the predicates of upstream. It does
not evaluate the predicates that only Neovim has, as upstream does not.
`inject.WithOffset` reads the directive `#offset!` of Neovim in an injection
query.

## Where is the API reference?

On [pkg.go.dev](https://pkg.go.dev/github.com/xo/transit). Each grammar package
has examples there, and `go test` runs them.

## Where do I ask a question or report a problem?

In [the issues of transit](https://github.com/xo/transit/issues).
