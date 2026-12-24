# Plan

The site shows transit to two readers: a Go developer who wants to parse or
highlight code, and a coding agent that writes code with transit. Every page
has an HTML form and a Markdown twin (D10).

## Status

On 2026-12-11, an agent drafted the site. On 2026-12-25, an agent updated it to
transit v0.13.1. Every page, tutorial and recording below exists. GitHub Pages publishes it from
`main` (D12).

## The pages

| Group       | Page                                                                       | What it gives                                                             |
| ----------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
|             | `/`                                                                        | what transit is, the tour recording, and a first program                  |
| Get started | `start/install`                                                            | the modules, and the command                                              |
| Get started | `start/first-program`                                                      | the tutorial `parse`                                                      |
| Get started | `start/command`                                                            | the flags of the command, with a recording                                |
| Tutorials   | `walk`, `query`, `highlight`, `edit`, `injections`, `complete`, `dialects` | one program of `tutorials/` each                                          |
| Guides      | `languages`                                                                | the tables of the languages and the gallery of their samples              |
| Guides      | `styles`                                                                   | the grid of the styles                                                    |
| Guides      | `sql`                                                                      | the SQL grammars, the code that they inject, and the dialects             |
| Guides      | `compare`                                                                  | transit, the bindings with cgo, and chroma                                |
| Guides      | `compatibility`                                                            | the commit of upstream, what is ported, the differences and the additions |
| Guides      | `faq`                                                                      | short answers                                                             |
| Project     | `about`                                                                    | why transit exists, the license and the code                              |
| Project     | `agents`                                                                   | the twins, `llms.txt` and `llms-full.txt`                                 |

## Open questions

1. GitHub Pages cannot send the canonical header of a twin (D12). If a
   search engine shows twins in place of pages, does the site move to a host
   that can send it?
2. Does the site need the web editor at `/admin/`? It came with the setup of
   usql-site. If no person edits the pages on the site, D3 can drop it.
3. Do the proposed decisions D3 to D11 hold? A maintainer confirms each one.
4. Does a logo come later? transit has none, so the site has a plain favicon
   of a small tree and a share image with the name and a code sample.
