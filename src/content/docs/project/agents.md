---
title: For agents
description: How a coding agent or an answer engine reads this site as Markdown, with llms.txt, llms-full.txt and a Markdown twin of each page.
sidebar:
  order: 2
---

Each page of this site has a Markdown twin. The twin is at the address of the
page with `.md`, such as [/start/install.md](/start/install.md) for
[/start/install/](/start/install/), and the HTML of each page links to it with
`<link rel="alternate" type="text/markdown">`. A twin holds the same facts as
its page:

- A tutorial holds its complete program and its expected output.
- A recording is a list of the commands that it types.
- The page of the languages holds the code sample of each language as text.

These files list the pages:

| File | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | the title, the description and the twin of each page, in the order of the sidebar |
| [/llms-full.txt](/llms-full.txt) | every page as Markdown, in one file |

To use transit in code, an agent reads [Your first
program](/start/first-program.md) and the tutorial for its task. The API
reference is on [pkg.go.dev](https://pkg.go.dev/github.com/xo/transit), and the
examples of each grammar package are there too.
