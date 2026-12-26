---
title: tree-sitter in pure Go, with no cgo
description: transit is a pure Go port of tree-sitter. It parses code incrementally, runs queries, finds injections and highlights 197 languages. A program that imports it needs only the Go toolchain.
hero:
  title: transit
  tagline: tree-sitter in pure Go
  actions:
    - text: Get started
      link: /start/install/
      icon: right-arrow
      variant: primary
    - text: See the languages
      link: /guides/languages/
      variant: secondary
    - text: GitHub
      link: https://github.com/xo/transit
      icon: external
      variant: minimal
---

transit is a pure Go port of [tree-sitter](https://tree-sitter.github.io/), the
parser generator and incremental parsing library. It builds a syntax tree of a
source file, and it updates the tree after an edit without a parse of the whole
file. Other Go packages for tree-sitter use cgo, so a program that imports one
needs a C compiler for each target. A program that imports transit needs the Go
toolchain and nothing else.

::cast[transit highlights a Go file, and a SQL file in the style dracula]{name="tour"}

## What transit gives you

- **The runtime of tree-sitter in Go**\
  The parser, the tree, the tree cursor and the query engine are a port of the C
  runtime of upstream, file by file. The module imports only the Go standard
  library.
- **197 languages as Go packages**\
  Go, Rust, Python, TypeScript, C, HTML, JSON, many dialects of SQL and more. A
  program builds only the grammars that it imports. See
  [Languages](/guides/languages/).
- **Incremental parsing**\
  After an edit, the parser reuses the parts of the old tree that did not change.
  See [Edit and parse again](/tutorials/edit/).
- **Injections**\
  The code in a string, such as the body of a PostgreSQL function in Python, is
  parsed with the grammar of its language. See
  [Injections](/tutorials/injections/).
- **Highlighting**\
  Each grammar holds its highlight query, and the package `styles` holds 168 color
  styles. See [Highlight code](/tutorials/highlight/) and
  [Styles](/guides/styles/).
- **Completion**\
  `Parser.StatesAt` gives the parse states at a cursor, so a program can list what
  can come next. See [Complete at a cursor](/tutorials/complete/).
- **The generator**\
  `transit generate` writes a parser from the `grammar.json` of a grammar, in C or
  in Go.
- **The command `transit`**\
  It highlights a file in a terminal, as HTML or as SVG. See
  [The command transit](/start/command/).

## A first program

```go
src := []byte(`{"name": "transit", "tags": [1, 2]}`)
parser := transit.NewParser()
if err := parser.SetLanguage(json.Language()); err != nil {
	log.Fatal(err)
}
tree, err := parser.Parse(context.Background(), src, nil)
if err != nil {
	log.Fatal(err)
}
fmt.Println(tree.RootNode())
```

[Your first program](/start/first-program/) gives the whole program and its
output. The API reference is on
[pkg.go.dev](https://pkg.go.dev/github.com/xo/transit).

## Who uses transit

- **[usql](https://github.com/xo/usql)**\
  A command-line client for SQL databases. It highlights SQL as you type.
- **[hail](https://github.com/xo/hail)**\
  A bash shell in pure Go. It colors the command line as you type.
- **[rline](https://github.com/xo/rline)**\
  A Go line editor. It uses transit for syntax highlighting.

This site also colors its code blocks with transit.

## For agents

Each page of this site is also Markdown: add `.md` to its address, as
[/start/install.md](/start/install.md). [/llms.txt](/llms.txt) lists the pages,
and [/llms-full.txt](/llms-full.txt) holds all of them in one file. See [For
agents](/project/agents/).
