---
title: The command transit
description: The command transit highlights code in a terminal, as an HTML page or as an SVG image, in 198 languages and 168 styles. It is pure Go.
sidebar:
  order: 3
---

The command `transit` highlights a text in a terminal, as an HTML page or as an
SVG image. It has 198 languages and each style of the package `styles`. If a
language has a small grammar and a larger one, the command uses the small one, as
[Languages](/guides/languages/) says. It is pure Go. [Install
transit](/start/install/#the-command) says how to get it.

::cast[A style, line numbers, the standard input, and HTML]{name="command"}

## Highlight a file

```sh
# highlight a file, with its language from its name
transit main.go
# another style, with line numbers and the background of the style
transit -s dracula -n -b main.go
# the standard input, with the name that gives its language
git show HEAD:main.go | transit --filename main.go
# an HTML page, and an SVG image
transit -f html query.sql > query.html
transit -f svg main.go > main.svg
```

The command finds the language from `--lang`, then from the name of the file,
then from a `#!` line. A text of a language that the command does not have
comes out as plain text. `transit languages` lists the languages, with their
aliases and their file extensions. `transit languages --json` writes the list as
JSON, with the Go package and the source repository of each language.

A template of a Helm chart has a name such as `deployment.yaml`, which gives
YAML. Name the language for it:

```sh
transit --lang helm templates/deployment.yaml
```

## Colors

The default style is `onedark`. `--style` takes the name of a style, or the
path of a style file, and `$TRANSIT_STYLE` gives the style when `--style` does
not. `transit styles` lists the names, and [Styles](/guides/styles/) shows each
one.

`--color` is `auto`, `always` or `never`. With `auto`, the command writes colors
only to a terminal, and not when `NO_COLOR` is set. `--color-depth` is `auto`,
`truecolor`, `256` or `16`.

## The code samples

The package `github.com/xo/transit/samples` holds a short code sample of each
language. The subcommand `preview` highlights them:

```sh
transit preview go
transit preview --all-styles python
transit preview -f svg --styles onedark,github --columns 2 postgres > postgres.svg
```

The images of [Languages](/guides/languages/) come from the last command. An
SVG image draws a red line under a parse error.

## The config file

The file `config.yaml` in the folder `transit` of your config folder, such as
`~/.config/transit/config.yaml`, gives the defaults of the flags. Each key is
the name of a flag, and a key of a subcommand is under its name. The command
line and `$TRANSIT_STYLE` win over the file. `--config FILE` or
`$TRANSIT_CONFIG` names another file.

```yaml
style: github
line-numbers: true
background: true
preview:
  styles: [onedark, github]
```

## The generator

`transit generate` writes a parser from the `grammar.json` of a grammar, as
`tree-sitter generate` does. `--abi` gives the language ABI version, 15 by
default.

::cast[A small grammar, and the parser in C that transit writes from it]{name="generate"}

`--backend` is `c` or `go`, and `c` is the default. The backend `go` writes the
grammar packages of transit. Its code imports an internal package of transit, so
it builds only in the repository of transit.
