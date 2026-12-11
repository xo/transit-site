# D11. The site is made to be found

Status: Proposed.

The maintainer asked on 2026-12-11 that the site be easy to find, for people
and for agents. An agent asked two other models, GPT and Gemini, what that
needs. This decision records what they agreed on, and what the site does.

## On the site

- Starlight writes the title, the description, the canonical link, the tags
  of Open Graph, the card of X and the sitemap of each page, from `site` in
  `astro.config.mjs` and the front matter of the page.
- `public/og.png` is the image that a shared link shows. `scripts/og.mjs`
  draws it from the code sample of Go.
- `src/components/Head.astro` adds JSON-LD: `SoftwareSourceCode` on the home
  page, `SoftwareApplication` on the page of the command, and `BreadcrumbList`
  on the other pages. The site does not use `FAQPage`, because Google shows
  its rich results only for sites of governments and of health.
- `public/robots.txt` allows every crawler and names the sitemap.
- The pages answer first. The first sentence of a page says what it gives,
  and the description says it again for a search result.
- The site has pages for the questions that people search: SQL in Go, a
  comparison with other packages, the compatibility with tree-sitter, and a
  page of questions. The comparison states differences of design, and it makes
  no claim of speed.
- Each recording has a text form (D8).

## Off the site

The work that is not in this repository is in docs/BACKLOG.md: the headers of
the twins, Search Console, Bing Webmaster Tools, the topics and the homepage of
the repository on GitHub, a link from the documentation of the package, and a
link from `xoxo.sh`. A post to a list or a forum outside `xo` is for a
maintainer to make.
