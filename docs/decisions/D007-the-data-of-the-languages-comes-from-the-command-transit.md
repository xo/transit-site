# D7. The data of the languages comes from the command transit

Status: Proposed.

The list of the languages, their aliases and file extensions, their code
samples, the list of the styles, and the images of the gallery come from the
command `transit` at the version that `go.mod` pins. `cmd/gen` runs
`go tool transit languages --json`, `styles` and `preview`, and writes
`src/data/generated/` and the SVG images of `public/gallery/` and
`public/styles/`. A page never holds such a list by hand.

The Go package and the source repository of each language come from
`transit languages --json` (W1). The group of each language is a table in
`cmd/gen`, because the command has no groups. `TestGroups` fails when the
command has a language that the table does not have.
