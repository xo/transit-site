---
title: Install transit
description: Add the transit runtime and the grammar packages that your program parses to a Go module, or install the command transit.
sidebar:
  order: 1
---

transit needs Go 1.27.1 or later. It does not need cgo or a C compiler.

## The library

Get the runtime, and the package of each grammar that your program parses:

```sh
go get github.com/xo/transit
go get github.com/xo/transit/grammars/json
```

The runtime imports only the Go standard library. Each grammar is a module of
its own, so your program builds only the grammars that it imports.
[Languages](/guides/languages/) lists the package of each language.

These modules hold the other parts of transit:

| Module | What it holds |
| --- | --- |
| `github.com/xo/transit` | the runtime: the parser, the tree, the queries, and the packages `inject` and `samples` |
| `github.com/xo/transit/grammars/...` | one module for each grammar, with its parser and its queries |
| `github.com/xo/transit/styles` | the color styles of the highlighting |
| `github.com/xo/transit/cmd/transit` | the command `transit` |

## The command

The command `transit` highlights a file in a terminal, as HTML or as SVG.
Install it with `go install`:

```sh
go install github.com/xo/transit/cmd/transit@latest
```

From `v0.13.0` on, Homebrew, apt and dnf install it too. On macOS and Linux,
install it from the Homebrew tap of xo:

```sh
brew install xo/xo/transit
```

On Debian and Ubuntu, install `transit` from the apt repository at
`apt.xoxo.sh`, for amd64 and arm64. The package holds the static binary of a
release, so it depends on nothing:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSLo /etc/apt/keyrings/transit.gpg https://apt.xoxo.sh/transit.gpg
echo 'deb [signed-by=/etc/apt/keyrings/transit.gpg] https://apt.xoxo.sh stable main' \
  | sudo tee /etc/apt/sources.list.d/transit.list
sudo apt update
sudo apt install transit
```

On RHEL, Fedora and other systems that use dnf, install `transit` from the RPM
repository at `rpm.xoxo.sh`, for x86_64 and aarch64:

```sh
sudo curl -fsSLo /etc/yum.repos.d/transit.repo https://rpm.xoxo.sh/transit.repo
sudo dnf install transit
```

Both repositories sign with the key whose fingerprint is
`676217B50889051349CA59A528421EF60123BBBF`.

Each release also has an archive of the command for Linux, macOS and Windows,
on amd64 and arm64, on the [releases page](https://github.com/xo/transit/releases).
Then check the version:

```sh
transit --version
```

[The command transit](/start/command/) shows what it does.

## Next

Write [your first program](/start/first-program/).
