---
title: Highlight code
description: Highlight Go code in a terminal with the highlight query of a transit grammar and a color style, in 24-bit color.
sidebar:
  order: 3
---

Each grammar package holds the queries of its grammar in `Queries`, such as
`queries/highlights.scm`. A highlight query gives a capture name, such as
`keyword` or `string`, to each node that it matches. The package `styles` gives
a color to each capture name. This program writes Go code to a terminal in the
colors of the style `onedark`.

::program{name="highlight"}

::cast[The program of this tutorial highlights its sample, then a Go file]{name="tutorial-highlight"}

The first capture of a node gives its color, and the text between the captures
has no color. `Color.To256` and `Color.To16` reduce a color for a terminal
with fewer colors.

For code in another language inside a string, such as SQL, read
[Injections](/tutorials/injections/). The command `transit` does all of this
for each language: see [The command transit](/start/command/).
