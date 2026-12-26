# transit-site backlog

This file records the planned work for the site. Each item names the files it
touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three rules
govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status in
that heading, as in `## W1. Export the table of the grammar packages: Done`.
The statuses in use are `Done`, `Dropped` and `Superseded by Wn`. A heading
with no status is open.

These numbers are separate from the `W` numbers of other `xo` repositories. A
reference to one of theirs names the repository.

## W1. Export the table of the grammar packages: Done

`cmd/gen` holds a table, `packages`, with the Go package, the source
repository and the group of each language, because the command `transit`
does not print them (D7). If `transit languages` printed the package and the
source, or the package `samples` exported them, `cmd/gen` could drop the
table. That is a change in `xo/transit`, which a maintainer decides.
`TestPackages` fails until the table has each language of the command.

`transit languages --json` prints the package and the source since transit
v0.15.0 (D171 of `xo/transit`). `cmd/gen` reads it since 2026-12-26, and its
table `groups` holds only the group of each language. `TestGroups` fails until
the table has each language of the command.

## W2. Set up the hosting of transit.xoxo.sh: Done

GitHub Pages publishes the site from the workflow (D12). The twins have no
canonical header, because GitHub Pages cannot send one. Open question 1 of
docs/PLAN.md asks whether that matters.

## W3. Make the site known to search engines

A maintainer does these steps after the site is live, because each one needs
an account or a post as the project (D11):

1. Add the site to Google Search Console and to Bing Webmaster Tools, and
   submit `https://transit.xoxo.sh/sitemap-index.xml` to each.
2. Set the homepage of `xo/transit` on GitHub to `https://transit.xoxo.sh`,
   and add topics such as `tree-sitter`, `go`, `golang`, `parser`,
   `syntax-highlighting` and `incremental-parsing`.
3. Link the site from the `README.md` of `xo/transit` and from the comment of
   the root package in `doc.go`, which pkg.go.dev shows.
4. Link the site from `xoxo.sh`, and from the sites of usql, rline and hail,
   which use transit.
5. Submit transit to the lists of Go packages and of tree-sitter tools, such
   as awesome-go and the list of bindings in the tree-sitter documentation.
   Each list is a repository outside `xo`, so only a maintainer posts there.
6. Post the site where Go developers read, such as the Go forum or
   r/golang, if a maintainer wants to.

Steps 2 and 3 are done since 2026-12-25.

## W4. Record a session with the generator: Done

The recording `generate` shows `transit generate` write a parser in C from a
small `grammar.json`, and `start/command` shows it. It does not use
`--backend go`, because the Go code builds only in the repository of transit.
Question 119 of the plan of `xo/transit` asks whether that changes.

## W5. Make the recordings again with transit v0.13.1: Done

The recordings of `public/casts/` show transit v0.13.1 since 2026-12-25.

## W6. Make the recordings again with transit v0.14.0: Done

The recordings of `public/casts/` show transit v0.14.0 since 2026-12-25. The
list of `transit languages` in `tour` starts with other languages.

## W7. Make the recordings again with transit v0.14.1: Done

The recordings of `public/casts/` show transit v0.14.1 since 2026-12-25.

## W8. Make the recordings again with transit v0.15.0: Done

The recordings of `public/casts/` show transit v0.15.0 since 2026-12-26. The
list of `transit languages` in `tour` starts with other languages.

## W9. Make the recordings again with transit v0.15.1: Done

The recordings of `public/casts/` show transit v0.15.1 since 2026-12-27.
