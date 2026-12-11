# transit-site

The site of [transit](https://github.com/xo/transit), at
[transit.xoxo.sh](https://transit.xoxo.sh). transit is a pure Go port of
tree-sitter: incremental parsing, queries, injections and syntax highlighting,
with no cgo.

The site is built with Astro and Starlight. Its pages are Markdown files in
`src/content/docs/`. It shows transit with:

- Tutorials, each a Go program in `tutorials/` that a test runs and checks.
- Recordings of the command `transit` in a terminal, made from scripts in
  `recordings/` and played with ghostty-web.
- The code sample of each language and each style, drawn by the command
  `transit`.
- Code blocks that transit colors.

Each page also has a Markdown twin for agents, at its address with `.md`, and
the site has `/llms.txt` and `/llms-full.txt`.

## Build it

You need Node.js, pnpm and Go. [CONTRIBUTING.md](CONTRIBUTING.md) gives the
versions.

```bash
pnpm install
pnpm run dev
```

## Documents

| Document                                             | What it holds                                         |
| ---------------------------------------------------- | ----------------------------------------------------- |
| [AGENTS.md](AGENTS.md)                               | the rules for a coding agent                          |
| [CONTRIBUTING.md](CONTRIBUTING.md)                   | the setup, the local check, and how to update transit |
| [docs/CONTENT.md](docs/CONTENT.md)                   | how a page is written                                 |
| [docs/RECORDING.md](docs/RECORDING.md)               | how a recording is made                               |
| [docs/DEPLOY.md](docs/DEPLOY.md)                     | the build, and what the host must do                  |
| [docs/PLAN.md](docs/PLAN.md)                         | the plan of the pages, and the open questions         |
| [docs/BACKLOG.md](docs/BACKLOG.md)                   | the known work that is not done                       |
| [docs/decisions/README.md](docs/decisions/README.md) | the decisions                                         |

## License

MIT. See [LICENSE](LICENSE).
