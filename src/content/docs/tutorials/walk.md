---
title: Walk a tree
description: Read the fields and the children of the nodes of a syntax tree with transit, and walk every node with a tree cursor.
sidebar:
  order: 1
---

A node gives its kind, its position, its text, its parent, its children and
its fields. A field is a name that the grammar gives to a child, such as the
`key` and the `value` of a pair of JSON. This program reads each pair of an
object by its fields, then walks every named node with a `TreeCursor`.

::program{name="walk"}

A cursor is faster than `Node.Child` for a walk of many nodes, because it keeps
its place in the tree. `Node.NamedChildren` gives the named children of a node
as an iterator. A named node is a node of a rule of the grammar, and an
anonymous node is a token such as `{` or `,`.

The API reference lists every method of
[Node](https://pkg.go.dev/github.com/xo/transit#Node) and of
[TreeCursor](https://pkg.go.dev/github.com/xo/transit#TreeCursor).
