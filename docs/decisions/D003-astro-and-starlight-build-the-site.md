# D3. Astro and Starlight build the site

Status: Proposed.

The site is built with Astro and its documentation theme Starlight, as the
sites of usql and chromedp are. Starlight gives the sidebar, the search, the
dark and the light theme, the sitemap and the tags of each page for search
engines. The Markdown processor is Satteri, so that a directive is a plugin
of a few lines (D4).

The site has a web editor, Sveltia CMS, at `/admin/`, as usql-site has.
`scripts/prepare.mjs` makes it at each build from `cms/`. A save in the
editor is a commit to `main`.
