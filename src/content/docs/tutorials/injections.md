---
title: Injections
description: "Parse code inside code with transit: the body of a PostgreSQL function in PL/pgSQL, as layers with the grammar of each language."
sidebar:
  order: 5
---

An injection is a part of a text in another language, such as a script in
HTML, or the body of a PostgreSQL function in PL/pgSQL. The injection query of a
grammar, `queries/injections.scm`, finds them. The package
`github.com/xo/transit/inject` reads the injection queries, and parses each
injection as a layer of its own. This program parses a function whose body is
in PL/pgSQL.

::program{name="injections"}

The layers are the function in `postgres`, its body in `plpgsql`, and each
expression of the body in `postgres` again. A highlighter colors each layer
with the highlight query of its language.

::cast[The command transit colors a body in PL/pgSQL and a body in PL/Python]{name="injections"}

A string of SQL is one token with its quotes. The option `inject.WithOffset()`
reads the directive `#offset!` of an injection query, as Neovim does, so that a
layer parses the text without its quotes. `inject.WithReplacer` replaces the
text of a node before a layer is parsed, such as a variable of a template.
[SQL](/guides/sql/) lists the code that each SQL grammar injects.
