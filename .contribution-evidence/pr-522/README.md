# go-pretty PR #522 output evidence

The same `main.go` public-API reproducer was run against:

- Before: `d0ccb2c4cc3ea1451fa7c994660f19d5d2a828ec` (PR base).
- After: `1ab1df2e91cfd75d61fd09f5eaca1c448adf4d65` (PR head).

Environment: Go 1.27.5, Linux amd64 under WSL. The portable toolchain was
downloaded from the official Go release site and verified against its published
SHA256 digest. Dependencies are the repository's declared modules.

Run `go run /absolute/path/to/main.go` from either checkout. The example starts
one tracker with `AutoStopDisabled: true`, sets its value to 150 of 100, and
captures the first complete frame emitted by the real progress renderer.
The individual bar has 30 inner cells; the overall bar derives an allocated
width of 54 cells from the configured layout.

The base draws 81 filled cells in that overall bar. The PR draws 54.

`before.txt` and `after.txt` preserve the captured stdout. The PNGs show that
verbatim output rendered on local pages using the same monospace font and
viewport. They are output captures, not screenshots of a native terminal UI.
No bar characters were edited. The explanatory titles are outside the output.

The source PR branch is unchanged; these evidence files are on a separate branch.
