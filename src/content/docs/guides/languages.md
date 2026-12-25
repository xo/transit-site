---
title: Languages
description: The 157 languages of transit, each a Go package, with its grammar, its file extensions and an image of its code sample, highlighted by transit.
sidebar:
  order: 1
tableOfContents:
  maxHeadingLevel: 2
---

Each language of transit is a Go package with its parser, its highlight query
and, for some, its injection query. xo writes most of the grammars in the
repository of transit. The tables link to the source of the others.

Most of the grammars are small. A small grammar reads the tokens of a language,
such as the keywords, the names, the strings and the comments, and it finds
function calls and groups in brackets. That is enough to highlight code, also
code that is not complete.

Some languages also have a larger grammar, which comes from another repository and
gives the full structure of the code. For these languages, the name of the small
package ends in `lite`, and the larger package has the name without `lite`. For
example, `grammars/golite` is small, and `grammars/go` is larger. The larger
grammar of a shell script is `grammars/bash`. The command `transit` uses the
small grammars.

::languages

## The code samples

Each image is the code sample of a language, as `transit preview -f svg
--styles onedark,github --columns 2 LANGUAGE` draws it. The text in each image
is real text, so you can select it.

::gallery
