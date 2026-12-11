# Recording

A recording is an asciicast v2 file in `public/casts/`. `cmd/record` makes it
from the script of the same name in `recordings/`. Never edit a recording by
hand, and never record one with another program (D5). A folder of
`public/downloads/` is also made by `cmd/record`, from the `downloads` of a
script.

## Make a recording

You need Go, CMake, Zig and a C compiler. The recorder writes the output to a
terminal of libghostty-vt, the terminal of Ghostty as a library, through the
Go module `go.mitchellh.com/libghostty`. `scripts/record.sh` builds
libghostty-vt the first time, from the version that `go.mod` pins, into
`~/.cache/transit-site/libghostty/`, and then runs the recorder.

Run the script, by its name, in the repository root:

```bash
bash scripts/record.sh tour
```

`bash scripts/record.sh -all` makes every recording again. `go run
./cmd/record` alone stops with an error, because the terminal of
libghostty-vt is only in a build with the build tag `ghostty`.

Before it records, the recorder builds the command `transit` at the version
that `go.mod` pins, and each program of `tutorials/`, into a temporary
folder. That folder comes first on the `PATH` of the recording. So a
recording types `transit` and gets the release that the site documents, and
it types `highlight` and gets the program of the tutorial
`tutorials/highlight/`. The `transit` on your own `PATH` does not matter.

For a new release of transit, update `go.mod` as CONTRIBUTING.md says, run
`bash scripts/record.sh -all`, and review the changes to the recordings
before you stage them.

## Write a script

```yaml
# What the recording shows, and the page that shows it.
title: Highlight code in a terminal with transit
size: 100x26
files:
  area.go: |
    package shapes
steps:
  - type: transit area.go
  - wait: "$ "
  - sleep: 2s
downloads:
  - area.go
```

| Key         | What it does                                                                                                                                        |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `title`     | the title of the recording                                                                                                                          |
| `size`      | the size of the terminal, as `COLSxROWS`. The default is `100x26`                                                                                   |
| `needs`     | the variables of the environment that the script needs                                                                                              |
| `files`     | files to write into the home directory before the recording. `${NAME}` is the value of the variable `NAME` of `needs`. Any other `$` stays as it is |
| `setup`     | commands that the recorder runs with the shell before the recording. They are not recorded                                                          |
| `steps`     | what to type, in order                                                                                                                              |
| `downloads` | files of the home directory to copy to `public/downloads/<name>/` after `setup`. The page of the recording links to them                            |

Each step has one key:

| Step           | What it does                                                                                     |
| -------------- | ------------------------------------------------------------------------------------------------ |
| `type: TEXT`   | types the text, then Enter                                                                       |
| `keys: TEXT`   | types the text with no Enter. `\t` is Tab and `\x1b` is Escape                                   |
| `wait: TEXT`   | waits until the terminal shows the text, for up to 20 seconds                                    |
| `sleep: 1.5s`  | waits, so that the reader can read                                                               |
| `secret: NAME` | types the value of the variable `NAME` of `needs`, then Enter, at a prompt that does not show it |

Wait for the shell prompt, `"$ "`, after each command, and end the script at
the shell prompt.

The page lists the commands of the `type` steps under the player, and the
Markdown twin of the page holds the same list (D8, D10). Write each command
so that a reader understands it without the recording.

## What the recorder does

1. It builds `transit` and the tutorials, as above.
2. It makes a new temporary directory, and uses it as the home directory and
   the working directory. No configuration of yours, such as
   `~/.config/transit/config.yaml`, reaches the recording.
3. It writes `files`, and runs `setup`.
4. It copies each file of `downloads` out of the home directory, before the
   recording changes it.
5. It starts `bash` in a pseudo-terminal of `size`, with the prompt `$ ` and
   `TERM=xterm-256color`. Only `PATH` comes from your environment, with the
   folder of the builds first.
6. It writes the output to a terminal of libghostty-vt, which answers the
   questions of the programs as Ghostty does. A cell of the terminal is 9 by
   19 pixels. `transit` writes 24-bit colors to it.
7. It types each step at a fixed speed, and records what the terminal shows.
8. It stops when the recording shows the value of a variable of `needs`, and
   writes `public/casts/<name>.cast` when it does not.

The player shortens every pause to 2 seconds at most.

## Show a recording

Add the directive to the page, on a line of its own:

```md
::cast[What the recording shows]{name="tour"}
```

The build stops when the recording does not exist.

`src/scripts/cast.ts` plays the recording in a terminal of ghostty-web (D8).
The terminal is in a window, whose bar shows the title that the output sets.
The figure shows the last frame, dimmed, until a reader presses play. A
directive with `poster="0:12"` shows the frame at that time instead. The
controls play from the start, play and pause, move to a position, and set
the speed from 0.5× to 2×. After a new recording, or a change to the player,
run the browser test that [CONTRIBUTING.md](../CONTRIBUTING.md) describes. It
plays every recording of every page.
