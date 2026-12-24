# D2. The site is static, and its pages are in this repository

Status: Decided, amended by D13.

The maintainer asked on 2026-12-11 for transit-site, a new repository that
shows transit, patterned on the site of chromedp. The site is static. Its
pages are Markdown files in this repository, next to the code that builds
the site.

## What follows

- A change to the shape of a page changes the schema and the pages in one
  commit.
- The site is built from `main`. There is no release step between a commit
  and the site.
- The code of transit stays in `xo/transit`. The site reads it only through
  the modules that `go.mod` pins.
