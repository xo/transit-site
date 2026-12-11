---
title: Split SQL by dialect
description: Split a SQL script into statements with the usql grammar of transit and the options of a SQL dialect, such as Oracle.
sidebar:
  order: 7
---

The package `github.com/xo/transit/grammars/usql` reads the input of
[usql](https://github.com/xo/usql): SQL statements, meta commands such as `\d`,
and variables such as `:name`. It is one grammar for every SQL dialect.
`usql.LanguageFor` gives the grammar with the options of a dialect. With the
options of Oracle, a procedure and an anonymous block are each one statement.

::program{name="dialects"}

The fields of `usql.Options` are `DollarQuotes`, `BlockComments`,
`SlashComments`, `HashComments`, `Backticks`, `DashComments`, `Brackets`,
`BackslashEscapes`, `BeginEndBlocks`, `AnonymousBlocks` and `Batches`. The
[API reference](https://pkg.go.dev/github.com/xo/transit/grammars/usql#Options)
says what each one does. [SQL](/guides/sql/) lists the grammars of the dialects.
