# photogrouper

Sorts a directory of photos into folders named for the date each photo was
taken, in `yyyy.mm.dd` form.

```
Pictures/dump/                 Pictures/dump/
  IMG_0001.jpg                   2024.03.21/
  IMG_0002.jpg          ->         IMG_0001.jpg
  IMG_0003.heic                    IMG_0002.jpg
  notes.txt                      2025.01.05/
                                   IMG_0003.heic
                                 notes.txt
```

Year first, every field zero-padded: the folders sort into date order by name
alone, so Finder and `ls` agree with the calendar without being told to sort by
anything else.

## Usage

```sh
photogrouper --source ~/Pictures/dump                          # sort in place
photogrouper --source /Volumes/CARD --dest ~/Pictures/Library  # import off a card
photogrouper --source ~/Pictures/dump --dry-run                # or -n
```

`--dest` defaults to `--source`, which sorts a directory in place. It may be on
a different volume and it does not have to exist yet.

Moving shows a progress bar, so a large batch visibly makes headway:

```
  [███████████████░░░░░░░░░░░░░░░]  1204/2380
```

It is drawn only when output is going to a terminal, so piping or redirecting
the report keeps it free of control characters.

Build it with `mise run build`, or `go build -o bin/photogrouper ./cmd/photogrouper`.

## How a photo is dated

1. **EXIF capture time** — `DateTimeOriginal`, falling back to the `DateTime`
   tag. This is what the camera recorded, and it survives copying and syncing.
2. **File modification time** — the value macOS Finder shows in its
   *Date Modified* column. Used for anything with no readable EXIF metadata,
   such as screenshots and raw formats the EXIF decoder does not understand.

A photo that yields neither is left where it is and reported.

## Guarantees

- **Date Modified never changes.** A rename does not disturb the timestamp, and
  it is read before the move and written back afterwards regardless. Sorting
  your library never re-dates it in Finder.
- **Nothing is ever overwritten.** If a file already occupies the destination,
  the incoming photo gets a `-1`, `-2` … suffix before its extension. The
  destination name is also claimed with an exclusive create before the rename,
  so a plain rename can never silently clobber a photo.
- **Works on camera cards and external drives.** exFAT and FAT32 support no
  hard links, so nothing here depends on them.
- **Photos protected in-camera still sort.** A protected image carries the FAT
  read-only attribute, which macOS surfaces as the immutable ("Locked") flag,
  and the kernel refuses to rename it. The flag comes off for the move and goes
  straight back on afterwards, so the photo ends up exactly as protected as it
  started — just in its date folder.
- **Re-running is safe.** Only the top level of the source is scanned, so photos
  already sorted into date folders are left alone.
- **Folders you have renamed keep working.** A destination folder counts as a
  given day's folder when the first word of its name is that date, whatever
  follows it. Rename `2024.03.21` to `2024.03.21 Bergen trip` and the next run
  adds to it rather than creating a bare `2024.03.21` beside it. The match is
  strict: the first word has to be the whole date in `yyyy.mm.dd` form, so
  `Bergen 2024.03.21` and `2024.03.21.raw` are not matches. Where two folders
  claim the same day, the first by name wins.
- **A dry run touches nothing.** The whole plan is decided before a single file
  moves, which is what makes `--dry-run` a faithful preview rather than a guess.

## What gets moved

Common image formats and the major raw formats — `.jpg`, `.png`, `.heic`,
`.tiff`, `.dng`, `.cr2`, `.nef`, `.arw`, `.raf` and friends. Videos are not
photos and are left alone.

Hidden files are ignored entirely. On exFAT and other volumes without native
extended attributes, macOS keeps a `._` sidecar beside every file and moves each
one itself when its partner is renamed, so there are none to sort and no reason
to list them.

Everything else stays put and is listed in the report.

## Development

```sh
mise run test      # go test -race ./...
mise run check     # format, vet, lint, test
```

Tests use [testify](https://github.com/stretchr/testify) for assertions and
mocks. New behaviour is written test-first.
