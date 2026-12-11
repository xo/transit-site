---
title: Complete at a cursor
description: List what can come at a cursor in a text that is not finished, with Parser.StatesAt and the lookahead iterator of transit.
sidebar:
  order: 6
---

A completion needs to know what can come at the cursor. `Parser.StatesAt`
gives the parse states at a byte offset, before the parser recovers from the
error of a text that is not finished. The lookahead iterator of each state gives
the symbols that the parser accepts there. This program lists what can come
after `{"a": 1, "b": `.

::program{name="complete"}

upstream tree-sitter does not have `StatesAt`. transit adds it, and
[Compatibility](/guides/compatibility/) lists the other additions. In an
injection, `inject.Layer.StatesAt` gives the parse states of one layer, such as
the body of a function in PL/pgSQL.
