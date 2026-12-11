# D12. The site is at https://transit.xoxo.sh

Status: Decided.

The maintainer decided on 2026-12-11 that the site is at
`https://transit.xoxo.sh`, on GitHub Pages of `xo/transit-site`, as the site
of usql is. `public/CNAME` holds the domain. The workflow
`.github/workflows/site.yml` builds the site and publishes `dist/` from
`main`. `site` in `astro.config.mjs` defaults to the address, and `SITE_URL`
changes it for a build at another address.

GitHub Pages cannot send a header of its own. So the Markdown twins have no
canonical header, and a search engine can index a twin. Each HTML page has
its canonical link, and each twin names its page on its third line (D10,
D11).
