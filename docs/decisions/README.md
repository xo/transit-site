# Decisions

Every decision of this project is a file in this folder, one per decision,
named by its number and its title. This table is the index. Find the number
here, then open the file.

Each file opens with its status. "Decided" means that a maintainer chose it.
"Proposed" means that an agent suggested it and no maintainer confirmed it. A
decision that changes an earlier one says so in its status, as "Amends D1",
and the earlier one says it back, as "Amended by D3".

A new decision gets the next number and a file of its own, named
`D<nnn>-<title>.md` with the number in three digits. Add its row here.
`TestTheDecisionIndexIsComplete` fails when a decision has no row or a row is
wrong.

transit, usql and the other `xo` repositories keep their own decision logs.
A reference to one of theirs names the repository, as in "transit's D149".

| #                                                                          | Decision                                                     | Status                            |
| -------------------------------------------------------------------------- | ------------------------------------------------------------ | --------------------------------- |
| [D1](D001-every-xo-repository-is-set-up-for-coding-agents-the-same-way.md) | Every xo repository is set up for coding agents the same way | Decided                           |
| [D2](D002-the-site-is-static-and-its-pages-are-in-this-repository.md)      | The site is static, and its pages are in this repository     | Decided, amended by D13           |
| [D3](D003-astro-and-starlight-build-the-site.md)                           | Astro and Starlight build the site                           | Proposed, amended by D13          |
| [D4](D004-a-page-is-markdown-and-anything-more-is-a-directive.md)          | A page is Markdown, and anything more is a directive         | Proposed, amended by D13          |
| [D5](D005-a-program-makes-the-recordings-from-scripts.md)                  | A program makes the recordings from scripts                  | Proposed                          |
| [D6](D006-the-pages-load-nothing-from-another-host.md)                     | The pages load nothing from another host                     | Proposed, amended by D13          |
| [D7](D007-the-data-of-the-languages-comes-from-the-command-transit.md)     | The data of the languages comes from the command transit     | Proposed                          |
| [D8](D008-the-recordings-play-in-ghostty-web.md)                           | The recordings play in ghostty-web                           | Proposed                          |
| [D9](D009-the-code-has-the-colors-of-transit.md)                           | The code has the colors of transit                           | Proposed                          |
| [D10](D010-every-page-has-a-markdown-twin-for-agents.md)                   | Every page has a Markdown twin for agents                    | Proposed                          |
| [D11](D011-the-site-is-made-to-be-found.md)                                | The site is made to be found                                 | Proposed                          |
| [D12](D012-the-site-is-at-https-transit-xoxo-sh.md)                        | The site is at https://transit.xoxo.sh                       | Decided                           |
| [D13](D013-the-site-has-no-web-editor.md)                                  | The site has no web editor                                   | Decided, amends D2, D3, D4 and D6 |
| [D14](D014-the-home-page-starts-with-the-share-image.md)                   | The home page starts with the layout of the share image      | Decided                           |
