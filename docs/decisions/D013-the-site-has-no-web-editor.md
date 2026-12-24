# D13. The site has no web editor

Status: Decided, amends D2, D3, D4 and D6.

The maintainer decided on 2026-12-25 to remove the web editor at `/admin/`.
The editor was Sveltia CMS. It came with the setup of usql-site.

## What follows

- A person or an agent edits a page as a file in `src/content/docs/`, and
  commits it with git.
- The folder `cms/`, the package `@sveltia/cms` and the three packages of its
  fonts are gone. `scripts/prepare.mjs` makes only the colors of the code
  blocks (D9).
- `/admin/` is an address that does not exist.
- `scripts/check-dist.mjs` checks every built page, with no exception (D6).
- A page stays a `.md` file (D4), because its Markdown twin holds its text
  (D10).
