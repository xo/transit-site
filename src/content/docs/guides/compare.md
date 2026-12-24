---
title: transit and other packages
description: How transit compares with the Go packages that use cgo for tree-sitter, and with chroma, a Go syntax highlighter with lexers.
sidebar:
  order: 4
---

This page says how transit differs from other Go packages that parse or
highlight code. It states differences of design. It does not compare speed,
because the site has no measurements of the other packages.

## Go packages for tree-sitter with cgo

The Go bindings of tree-sitter, such as `github.com/tree-sitter/go-tree-sitter`
and `github.com/smacker/go-tree-sitter`, call the C runtime of tree-sitter
through cgo, and each grammar is C code.

| | transit | a binding with cgo |
| --- | --- | --- |
| A C compiler for each target | no | yes |
| `CGO_ENABLED=0` builds | yes | no |
| Cross-compile with `GOOS` and `GOARCH` alone | yes | no, unless you set up a C cross compiler |
| The runtime | a port of the C runtime in Go | the C runtime |
| The grammars | Go packages, which the Go backend of the generator writes | C code from the repository of each grammar |
| The grammars that you can use | the 117 languages of transit, or a grammar that you generate with `transit generate --backend go` | any grammar with C sources |

A binding with cgo can load any grammar of the tree-sitter ecosystem from its C
sources. A grammar for transit must be generated as Go code. transit follows
upstream tree-sitter commit by commit, and
[Compatibility](/guides/compatibility/) says which commit.

## chroma

[chroma](https://github.com/alecthomas/chroma) is a Go syntax highlighter. Its
lexers match tokens with regular expressions. transit builds a syntax tree, and
its highlight queries match nodes of the tree.

| | transit | chroma |
| --- | --- | --- |
| What it reads | a syntax tree of the whole text | a stream of tokens |
| Code inside code | injections, as layers with their own grammar | the lexers of some languages call other lexers |
| After an edit | parses again and reuses the old tree | lexes again |
| Beyond colors | queries, fields, parse errors, completion with `StatesAt` | tokens only |
| Languages | 117 | many more |
| Styles | 168, which include the styles of chroma | the styles of chroma |

If you need only colors for many languages, chroma has more of them. If you
need the structure of the code, such as where a function starts, or code inside
strings, transit gives a syntax tree. For that, use a larger grammar where a
language has two, as [Languages](/guides/languages/) says.
