# D9. The code has the colors of transit

Status: Proposed.

The code blocks of the pages are colored by transit, with the style
`onedark`, the default style of the command `transit`. The site shows the
output of transit in each block.

- `highlight/main.go` is a program of the root module that colors a code
  block. It loads each grammar of transit that a fence names, with its
  injection query, and parses the injected layers with `inject.WithOffset()`.
  Inside a layer, it clears the colors of the parent before it colors the
  layer, so the body of a function in PL/Python has the colors of Python.
- `scripts/prepare.mjs` runs before each build. `src/lib/highlight.mjs`
  collects every code block of the pages and the code of each tutorial, runs
  `go run ./highlight`, and writes `src/data/generated/highlight.json`. The
  build makes the file again, and the repository does not hold it.
- A block that the file does not hold, such as a block of YAML, keeps the
  colors of Expressive Code with the theme `one-dark-pro`, so every block
  looks the same.
