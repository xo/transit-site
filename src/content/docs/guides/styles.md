---
title: Styles
description: The 168 color styles of transit for syntax highlighting, dark and light, each shown on a code sample of Go.
sidebar:
  order: 2
---

The module `github.com/xo/transit/styles` gives a color to each capture name of
a highlight query. It holds the styles of chroma, converted to the capture names
of tree-sitter, and styles that xo makes. A program gets a style by its name:

```go
style, ok := styles.Get("onedark")
if !ok {
	log.Fatal("no style onedark")
}
fg := style.Lookup("keyword").Fg
```

`Lookup` falls back from a name such as `function.method` to `function`.
`LookupLanguage` first looks up the name with the language, such as
`keyword.sql`, so a style can color one language apart. The command `transit`
takes a style with `-s NAME`.

::styles
