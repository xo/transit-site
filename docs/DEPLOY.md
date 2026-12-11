# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it. The site is at `https://transit.xoxo.sh`, on
GitHub Pages (D12).

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, which makes `public/admin/` and
the colors of the code blocks (D9), then `astro build`. The colors come from
the program `highlight/`, so the build needs Go. These variables change it:

| Variable       | What it sets                                                                | Default                                  |
| -------------- | --------------------------------------------------------------------------- | ---------------------------------------- |
| `SITE_URL`     | the address of the site, for the canonical links, the sitemap and the twins | `https://transit.xoxo.sh`                |
| `CMS_AUTH_URL` | the service that signs an editor in to GitHub                               | none, so an editor signs in with a token |

The build does not run `cmd/gen`, `scripts/og.mjs` or the recorder. Their
files are committed. CONTRIBUTING.md says when to make them again.

## GitHub Pages

`.github/workflows/site.yml` runs `scripts/precommit.sh` and the browser test
for every push and pull request. On `main`, it then publishes `dist/` to
GitHub Pages. The source of GitHub Pages in the settings of the repository
must be "GitHub Actions". `public/CNAME` holds `transit.xoxo.sh`, the custom
domain.

GitHub Pages serves a page as a folder, as `/start/install/`, and
`dist/404.html` for an address that does not exist. It cannot send a header of
its own. A host that can send headers would add
`Link: <https://transit.xoxo.sh/start/install/>; rel="canonical"` to the twin
`/start/install.md`, so that a search engine indexes the page and not the twin
(D11).

## The editor

The editor is served at `/admin/`. A save is a commit to `main`. An editor
signs in with a GitHub token that can write to `xo/transit-site`: a
fine-grained token with "Contents: read and write" for that repository.
