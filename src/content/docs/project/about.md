---
title: About transit
description: Why transit exists, who makes it, its license, and where its code and this site live.
sidebar:
  order: 1
---

transit is a pure Go port of tree-sitter. [xo](https://github.com/xo), the
group that makes [usql](https://github.com/xo/usql), makes it for usql and for
[rline](https://github.com/xo/rline), a Go line editor. usql completes SQL from
the context at the cursor, and rline highlights the syntax as the user types.
Both are Go programs that build with no C compiler, so they need a parser in Go.
[hail](https://github.com/xo/hail), a bash shell in pure Go, also uses transit to
color the command line.

transit gives parsing information only. It does not decide what a node means,
such as whether an identifier names a table or a column. The program that uses
it decides.

## License

transit is under the MIT license, with the copyright line of upstream
tree-sitter. Each grammar keeps the license of its repository.

## The code

- The library and the command: [github.com/xo/transit](https://github.com/xo/transit)
- The API reference: [pkg.go.dev/github.com/xo/transit](https://pkg.go.dev/github.com/xo/transit)
- This site: [github.com/xo/transit-site](https://github.com/xo/transit-site)

The site colors its code blocks and draws its images with transit, and its
recordings run the command `transit` and the programs of the tutorials.
