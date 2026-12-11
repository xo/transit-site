# D5. A program makes the recordings from scripts

Status: Proposed.

A recording is a file of `public/casts/` in the format asciicast v2. The
program `cmd/record`, which comes from usql-site, makes it from a script of
`recordings/`. It runs bash in a terminal of libghostty-vt, types the steps of
the script, and writes what the terminal shows. A person never records by
hand, so each recording can be made again when transit changes.

The recorder builds the command `transit` at the version that `go.mod` pins,
and each program of `tutorials/`, into a folder that comes first on the
`PATH`. A recording shows the release of transit that the site documents.

`TestEveryRecordingHasAScript` fails when a recording has no script, or a
script no recording. docs/RECORDING.md says how to record.
