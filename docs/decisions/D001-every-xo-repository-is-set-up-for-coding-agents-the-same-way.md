# D1. Every xo repository is set up for coding agents the same way

Status: Decided.

The maintainer decided on 2026-09-27 that every repository in the `xo`
namespace is set up for coding agents the same way. dbmeta records the
standard as its D110. This decision adopts it for transit-site, as usql-site
does in its D1.

## The files

In the root:

- `README.md`, for a person who finds the project.
- `AGENTS.md`, which holds the rules for a coding agent.
- `CLAUDE.md`, which holds one line, `@AGENTS.md`, so that Claude Code reads
  the same rules. It is a file and not a symbolic link.
- `CONTRIBUTING.md`, for a person who changes the project.
- `skills-lock.json`, which names the source of each skill.

In `docs/`: `PLAN.md`, `BACKLOG.md`, and `decisions/` with one file per
decision and an index.

## The skills

The repository commits `simple-english` and `go-pedantry`, each as an ordinary
folder in `.agents/skills/<name>` and in `.claude/skills/<name>`.
`TestSkillsAreCopies` fails on a link, on a missing copy and on two copies
that differ.

## The tests

`internal/repo` checks the files: `TestClaudeImportsAgents`,
`TestTheRootHoldsFourDocuments`, `TestSkillsAreCopies` and
`TestTheDecisionIndexIsComplete`.
