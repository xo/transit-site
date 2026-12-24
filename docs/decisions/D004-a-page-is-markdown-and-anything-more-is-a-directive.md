# D4. A page is Markdown, and anything more is a directive

Status: Proposed, amended by D13.

A page is a `.md` file, never `.mdx`, so that its Markdown twin can hold its
text (D10). A page imports no component. Anything that is more than Markdown is a leaf
directive on a line of its own, which `src/lib/directives.mjs` expands:

- `::cast[caption]{name="..."}` shows a recording (D5, D8).
- `::program{name="..."}` shows the code of a tutorial and its output.
- `::languages` shows the tables of the languages.
- `::gallery` shows the code sample of each language as an image.
- `::styles` shows the grid of the styles.

Each directive also has a Markdown form, which the twin of the page holds
(D10). A program of a tutorial is a Go program in `tutorials/<name>/`, and
`tutorials/tutorials_test.go` runs it and compares its output with
`expected.txt`. So the code that a page shows is code that runs.
