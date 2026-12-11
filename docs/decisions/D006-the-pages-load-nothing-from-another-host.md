# D6. The pages load nothing from another host

Status: Proposed.

The pages load no font, script, style, image or analytics from another host.
Every file is served from the site itself. `scripts/check-dist.mjs` checks the
built pages, and the browser test checks the network requests of the pages
with recordings. The web editor at `/admin/` is the one exception, and only
for what Sveltia CMS loads that is not copied here.

A reader is not tracked, and a page works when another host is down.
