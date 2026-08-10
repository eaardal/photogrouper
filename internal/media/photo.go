// Package media decides which files in a directory are photos.
package media

import (
	"path/filepath"
	"strings"
)

// photoExtensions lists the file extensions treated as photos, in lowercase.
// It covers the common consumer formats plus the raw formats produced by the
// major camera makers. Videos are deliberately absent: this tool sorts photos.
var photoExtensions = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".jpe":  {},
	".png":  {},
	".gif":  {},
	".bmp":  {},
	".webp": {},
	".avif": {},
	".heic": {},
	".heif": {},
	".tif":  {},
	".tiff": {},
	".dng":  {}, // Adobe
	".cr2":  {}, // Canon
	".cr3":  {}, // Canon
	".crw":  {}, // Canon
	".nef":  {}, // Nikon
	".nrw":  {}, // Nikon
	".arw":  {}, // Sony
	".srf":  {}, // Sony
	".sr2":  {}, // Sony
	".orf":  {}, // Olympus
	".rw2":  {}, // Panasonic
	".raf":  {}, // Fujifilm
	".pef":  {}, // Pentax
	".srw":  {}, // Samsung
	".raw":  {},
}

// IsPhoto reports whether a file name looks like a photo this tool should sort.
//
// Hidden files are always excluded. That keeps macOS bookkeeping out of the way:
// .DS_Store carries no photo, and AppleDouble sidecars such as ._IMG_1234.jpg
// hold a resource fork rather than an image, so moving them independently of
// their parent file would corrupt the pair.
func IsPhoto(filename string) bool {
	if strings.HasPrefix(filename, ".") {
		return false
	}

	_, ok := photoExtensions[strings.ToLower(filepath.Ext(filename))]

	return ok
}
