# D10. Every page has a Markdown twin for agents

Status: Proposed.

Each page has a Markdown twin at its address with `.md`, as on the site of
chromedp. `/llms.txt` lists the twins in the order of the sidebar, and
`/llms-full.txt` holds all of them in one file. The HTML of each page links
its twin with `<link rel="alternate" type="text/markdown">`.

A twin comes from the same file as the page, and `src/lib/directives.mjs`
gives the Markdown form of each directive. A tutorial holds its program and
its output, and a recording holds the list of its commands. So the twin holds
the same facts as the page.

The HTML page is the canonical form for a search engine. The twins and
`llms.txt` are for agents (D11).
