---
title: Edit and parse again
description: Parse a text again after an edit with transit, reuse the old tree, and find the ranges whose syntax changed.
sidebar:
  order: 4
---

tree-sitter parses incrementally. After an edit, tell the old tree about the
edit with `Tree.Edit`, and parse the new text with the old tree. The parser
reuses the parts of the old tree that the edit did not change.
`Tree.ChangedRanges` gives the ranges whose syntax changed, so a line editor
colors only those ranges again.

::program{name="edit"}

An edit gives its positions both as bytes and as points, a row and a column.
`ExampleInputEdit` of the root package computes the points of an edit on a
text of several rows.
