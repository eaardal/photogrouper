# photogrouper

CLI that sorts a directory of photos into `yyyy.mm.dd` folders named for the date
each photo was taken. See README.md for behaviour and guarantees.

## Architecture

Each package owns one decision, and the pipeline runs in that order:

| Package               | Responsibility                                            |
| --------------------- | --------------------------------------------------------- |
| `internal/scan`       | Lists files in the source and existing folders in the dest |
| `internal/media`      | Decides which file names are photos                        |
| `internal/photodate`  | Resolves when a photo was taken (EXIF, then modification time) |
| `internal/grouping`   | Builds the `Plan`: which photo goes where. Touches nothing |
| `internal/mover`      | Executes the plan against the filesystem, in parallel      |
| `internal/progress`   | The single-line progress bar drawn during moving           |
| `internal/app`        | urfave/cli wiring and the human-readable report            |

Two invariants hold this together:

- **Planning is pure.** `grouping.Planner.Build` decides every destination path
  up front, including collision suffixes and which existing folder each day
  belongs in. Everything it needs arrives in a `grouping.Input` gathered by the
  caller, so planning touches no filesystem at all. That is what makes
  `--dry-run` an exact preview, and what lets the movers run concurrently
  without coordinating.
- **Moving preserves timestamps and never clobbers.** `mover.FileMover` claims
  the destination name with an `O_CREATE|O_EXCL` placeholder, then renames the
  photo over its own placeholder. The exclusive create is what makes overwriting
  impossible; the rename leaves the modification time alone, and it is written
  back explicitly afterwards anyway.

  Do not "simplify" this to a bare `os.Rename` — that silently destroys a file
  already at the destination. Do not reach for `os.Link` either: exFAT and FAT32
  have no hard links, and that is what camera cards and portable drives use.
  Both mistakes have been made here already.

## Platform quirks this code exists to handle

All three were found by running against a real exFAT drive, not in tests:

- **No hard links.** exFAT has none, so the no-clobber guarantee is built from
  `O_EXCL` plus rename instead.
- **Immutable photos.** Cameras set the FAT read-only attribute on images
  protected in-camera; macOS maps it to `UF_IMMUTABLE`, which blocks rename
  outright. `protection.go` lifts the flag and puts it back. Order matters:
  `os.Chtimes` also fails on an immutable file, so the timestamp is restored
  *before* the flag goes back on. The `syscall` parts are behind `darwin` build
  tags with a no-op fallback, so the module still builds elsewhere.
- **`._` AppleDouble sidecars.** macOS writes one beside every file on exFAT and
  relocates each itself when its partner is renamed. `scan` ignores hidden files
  entirely — do not try to move them, and do not report them either, or a card
  dump buries the real output.
- **Different volumes.** Once `--dest` exists, source and destination are often
  on separate filesystems and `os.Rename` fails with `EXDEV`. `crossdevice.go`
  copies and then unlinks. Its close error is checked deliberately: the source
  is deleted on the strength of that copy. This is the one place tested from
  inside the package, because the path cannot be reached through the public API
  without a second filesystem to move between.

## Testing

- **Mock library: `testify/mock`.** Use it for interface doubles; do not mix in
  another mocking library. `testify/assert` and `testify/require` for assertions.
- Test-first. Every package is tested through its public API (`package x_test`).
- `internal/testfixtures` builds synthetic JPEGs carrying real EXIF metadata, so
  tests exercise the actual decoder rather than a stub.
- Run with `-race`: the mover is concurrent.

## Dependencies

- `urfave/cli/v3` — CLI framework (requested for this project).
- `rwcarlsen/goexif` — EXIF decoding. Archived upstream but stable, and the
  format it parses does not change.
- `charmbracelet/log` — terminal-friendly fatal error output in `main`.
- `stretchr/testify` — assertions and mocks.
