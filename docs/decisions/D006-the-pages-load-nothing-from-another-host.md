# D6. The pages load nothing from another host

Status: Proposed, amended by D13.

The pages load no font, script, style, image or analytics from another host.
Every file is served from the site itself. `scripts/check-dist.mjs` checks the
built pages, and the browser test checks the network requests of the pages
with recordings. No page is an exception (D13).

A reader is not tracked, and a page works when another host is down.
