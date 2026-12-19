# Content

Every page of the site is a Markdown file in `src/content/docs/`. The folder
of a page is its group in the sidebar, and its file name is its address:
`src/content/docs/guides/sql.md` is `https://transit.xoxo.sh/guides/sql/`.

## The groups

| Folder                      | Group of the sidebar | Editor collection                  |
| --------------------------- | -------------------- | ---------------------------------- |
| `src/content/docs/index.md` | the home page        | `cms/collections/00-home.yml`      |
| `start/`                    | Get started          | `cms/collections/10-start.yml`     |
| `tutorials/`                | Tutorials            | `cms/collections/20-tutorials.yml` |
| `guides/`                   | Guides               | `cms/collections/30-guides.yml`    |
| `project/`                  | Project              | `cms/collections/90-project.yml`   |

The home page uses the template `doc` of Starlight, with the sidebar, as every
other page does. Its hero holds the title, the tagline and the buttons.

To add a group, add four things in one change: the folder, a group in the
`sidebar` of `astro.config.mjs`, a row in `groups` of `src/lib/twins.ts`, and
a file in `cms/collections/`. A collection with no `fields` gets the fields of
`cms/fields/page.yml`.

## The front matter

```md
---
title: Query a tree
description: Find nodes in a syntax tree with a tree-sitter query in Go.
sidebar:
  order: 2
---
```

`title` is required. `description` is the text that search engines, link
previews and `llms.txt` show. Write it as one or two full sentences that say
what the page gives, with the words that a person searches for, such as
"tree-sitter", "Go" and "no cgo" (D11). Put a value that holds `: ` in
double quotes. `sidebar.order` sets the place of the page in its group, from 1.

## Write a page

- Follow the `simple-english` skill. One task or one topic for each page.
- Start with what the reader gets. The first sentence answers the question
  of the page.
- Show a command in a code block with the language, such as `sh`. Leave out
  the `$` prompt, so that the copy button copies a command that runs.
- Run every command with the release of transit that `go.mod` pins, before
  you write it.
- Link to another page by its address, such as `/guides/sql/`. The build
  stops on a link to a page that does not exist, and on a link to a heading
  that the page does not have.
- Do not copy a list of languages, extensions or styles into a page. See
  rule 5 of `AGENTS.md`.
- Do not claim what the site cannot show, such as speed. See rule 8 of
  `AGENTS.md`.

## Code blocks

A code block of a language that transit has a grammar for has the colors of
the style `onedark` of transit (D9). The fences are `bash`, `sh`, `c`, `cpp`,
`go`, `html`, `java`, `javascript` or `js`, `json`, `mysql`, `plpgsql`,
`postgres`, `python` or `py`, `ruby`, `rust`, `sql`, `ts` or `typescript`, and
`usql`. A block of `sql` is read as PostgreSQL. The list is in
`highlight/main.go`.

A block may name a file after the language, as `title="main.go"`. The name
shows in the bar of the block. A block with anything else after the language
stays with Expressive Code. The other languages, such as `yaml`, also stay
with Expressive Code, which uses the theme `one-dark-pro`, so that every code
block looks the same.

## Directives

A page holds Markdown and these directives, and nothing else (D4):

| Directive                                      | What it shows                                                                                                                       |
| ---------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `::cast[caption]{name="tour"}`                 | the recording `public/casts/tour.cast`, with the list of its commands. An optional `poster="0:12"` shows that frame before it plays |
| `::program{name="query"}`                      | the program `tutorials/query/main.go` and its output, from `expected.txt`                                                           |
| `::languages`                                  | the tables of the languages, by group                                                                                               |
| `::gallery`                                    | the image of the code sample of each language                                                                                       |
| `::styles`                                     | the grid of the styles                                                                                                              |
| `:::note`, `:::tip`, `:::caution`, `:::danger` | Starlight's asides, ended by `:::`                                                                                                  |

[RECORDING.md](RECORDING.md) says how to make a recording.

The build stops on a directive that is wrong, such as a recording or a
program that does not exist.

## A tutorial

A tutorial is a page of `tutorials/` and a Go program of the same name in
`tutorials/<name>/`:

1. Write `main.go`, a complete program with a comment that starts with
   `// Command <name>`.
2. Run it, and write its output to `expected.txt`.
3. Write the page, with `::program{name="<name>"}`. Say what the program does
   before the directive, and what to read next after it.

`tutorials/tutorials_test.go` builds each program and fails when its output
is not `expected.txt`. The recorder builds each program as a command of its
name, so a recording can run it.

## Pictures

The editor saves a picture to `public/images/`, and a page shows it as
`![text](/images/name.png)`. Give every picture a text that says what it
shows.
