# Rules for agents working on transit-site

This repository is the site of transit, at `https://transit.xoxo.sh`. transit
is a pure Go port of tree-sitter, in `xo/transit`. The site is a static site
built with Astro and Starlight. Its pages are Markdown files in this
repository. This file holds the rules that an agent can break without
noticing. The reasons are in the documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                              | Document                                             |
| ----------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page                                        | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Making a terminal recording                                       | [docs/RECORDING.md](docs/RECORDING.md)               |
| Building and publishing the site                                  | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The plan of the pages, and the questions open for the maintainers | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                  | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                    | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, and checking a change                                 | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                              | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. `public/admin/` is made by
   `scripts/prepare.mjs` from `cms/`. A file of `public/casts/` and a folder
   of `public/downloads/` are made by `cmd/record` from the script of the same
   name in `recordings/`. `src/data/generated/languages.json`,
   `src/data/generated/styles.json` and the images of `public/gallery/` and
   `public/styles/` are made by `go run ./cmd/gen` (D7). `public/og.png` is
   made by `node scripts/og.mjs`. `src/data/generated/highlight.json` is made
   by each build (D9), and it is not committed. Change the source, then make
   the file again.

2. A page is a `.md` file, never `.mdx`, so that the web editor can open it.
   A page imports no component. Anything that is more than Markdown is a
   directive of `src/lib/directives.mjs`, with an HTML form and a Markdown
   form for the twin of the page (D4, D10).

3. A field of a page is in two places: the schema in `src/content.config.ts`
   and the editor fields in `cms/fields/page.yml` or `cms/collections/`.
   Change both in the same change. A new folder of pages also needs a group
   in the sidebar in `astro.config.mjs`, in `groups` of `src/lib/twins.ts`,
   and a file in `cms/collections/`.

4. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/precommit.sh` checks the built pages
   (D6).

5. Facts about transit come from transit. Do not copy a list of languages,
   extensions or styles into a page by hand. Use `::languages`, `::gallery`
   and `::styles`, which read the files that `cmd/gen` writes. A fact in the
   text of a page, such as an API or a flag, must hold in the release that
   `go.mod` pins. Read the code of that release before you write it.

6. The code of a tutorial is a program in `tutorials/<name>/main.go`, with its
   output in `expected.txt`. A page shows it with `::program`. Do not put a
   complete program in a code block of a page. A short fragment is allowed.

7. Every command that a page shows must work with the release that `go.mod`
   pins. Run it before you write it. A recording is the best proof.

8. The site makes no claim that it cannot show. It does not say that transit
   is faster than another package, or that many projects use it. A comparison
   states differences of design (D11).

9. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/` (D1).

10. Backlog identifiers are append only. Never reuse a `W` number and never
    renumber one.

11. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact, and `pnpm-lock.yaml` is
    committed.

12. Do not post to a repository outside `xo`, and do not submit the site to
    a list, a forum or a search engine. The maintainers do that. The items
    are in docs/BACKLOG.md.

## Writing

The pages and the documents are written in plain English. Short sentences,
the active voice, no semicolons and no em dashes. State the fact rather than
its importance. The first sentence of a page says what the page gives, for a
reader and for a search result (D11).

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet` and `go test` of the Go packages, a `go vet` of
`test/`, the tests of the plugins of `src/lib/`, prettier, `astro check`, the
build, and a check of the built pages. It prints one verdict on its last
line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...`, `./highlight/...` and
`./tutorials/...`, and never `./...`.

`test/` is a Go module of its own, so that chromedp stays out of the root
`go.mod`. It holds the browser test of the recordings, which the local check
vets and does not run. CONTRIBUTING.md says how to run it.

## Sibling repositories

| Repository   | What it holds                                                                                                      |
| ------------ | ------------------------------------------------------------------------------------------------------------------ |
| `xo/transit` | The library and the command that the site shows. `go.mod` pins its release, and `go tool transit` runs the command |
| `xo/usql`    | A program that uses transit. Its site, usql-site, is the source of the recorder and the player                     |

Do not change a sibling repository from here. If transit must change for a
page, for example to export a table that `cmd/gen` needs, add an item to
`docs/BACKLOG.md` here and tell a maintainer.
