---
title: Install transit
description: Add the transit runtime and the grammar packages that your program parses to a Go module, or install the command transit.
sidebar:
  order: 1
---

transit needs Go 1.27.1 or later. It does not need cgo or a C compiler.

## The library

Get the runtime, and the package of each grammar that your program parses:

```sh
go get github.com/xo/transit
go get github.com/xo/transit/grammars/json
```

The runtime imports only the Go standard library. Each grammar is a module of
its own, so your program builds only the grammars that it imports.
[Languages](/guides/languages/) lists the package of each language.

These modules hold the other parts of transit:

| Module | What it holds |
| --- | --- |
| `github.com/xo/transit` | the runtime: the parser, the tree, the queries, and the packages `inject` and `samples` |
| `github.com/xo/transit/grammars/...` | one module for each grammar, with its parser and its queries |
| `github.com/xo/transit/styles` | the color styles of the highlighting |
| `github.com/xo/transit/cmd/transit` | the command `transit` |

## The command

The command `transit` highlights a file in a terminal, as HTML or as SVG.
Install it with `go install`:

```sh
go install github.com/xo/transit/cmd/transit@latest
```

Each release also has an archive of the command for Linux, macOS and Windows,
on amd64 and arm64, on the [releases page](https://github.com/xo/transit/releases).
Then check the version:

```sh
transit --version
```

[The command transit](/start/command/) shows what it does.

## Next

Write [your first program](/start/first-program/).
