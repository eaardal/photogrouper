// Package testfixtures builds synthetic media files for use in tests.
package testfixtures

import (
	"encoding/binary"
	"time"
)

const (
	tiffMagic           = 42
	exifDateTimeTag     = 0x0132
	asciiFieldType      = 2
	exifTimeLayout      = "2006:01:02 15:04:05"
	dateTimeLength      = 20 // 19 characters plus a NUL terminator.
	firstIFDOffset      = 8  // The IFD starts immediately after the TIFF header.
	dateTimeValueOffset = 26 // 8-byte header + 2-byte count + 12-byte entry + 4-byte next-IFD pointer.
	app1LengthFieldSize = 2
)

var (
	exifHeader   = []byte("Exif\x00\x00")
	startOfImage = []byte{0xFF, 0xD8}
	app1Marker   = []byte{0xFF, 0xE1}
	endOfImage   = []byte{0xFF, 0xD9}
)

// JPEGWithDateTime builds the smallest valid JPEG that carries a readable EXIF
// DateTime tag, so tests can create a photo whose capture time is known exactly.
func JPEGWithDateTime(taken time.Time) []byte {
	segment := append(append([]byte{}, exifHeader...), tiffBlockWithDateTime(taken)...)

	jpeg := append(append([]byte{}, startOfImage...), app1Marker...)
	jpeg = binary.BigEndian.AppendUint16(jpeg, uint16(len(segment)+app1LengthFieldSize))
	jpeg = append(jpeg, segment...)

	return append(jpeg, endOfImage...)
}

// JPEGWithoutExif builds a JPEG with no metadata segment at all, for exercising
// the fallback path when a file carries no capture time of its own.
func JPEGWithoutExif() []byte {
	return append(append([]byte{}, startOfImage...), endOfImage...)
}

// tiffBlockWithDateTime lays out a little-endian TIFF header followed by a
// single-entry IFD holding the DateTime tag. All offsets are relative to the
// start of this block, which is how EXIF defines them.
func tiffBlockWithDateTime(taken time.Time) []byte {
	le := binary.LittleEndian

	block := []byte("II") // Little-endian byte order marker.
	block = le.AppendUint16(block, tiffMagic)
	block = le.AppendUint32(block, firstIFDOffset)

	block = le.AppendUint16(block, 1) // Entry count.
	block = le.AppendUint16(block, exifDateTimeTag)
	block = le.AppendUint16(block, asciiFieldType)
	block = le.AppendUint32(block, dateTimeLength)
	block = le.AppendUint32(block, dateTimeValueOffset)
	block = le.AppendUint32(block, 0) // No further IFDs.

	block = append(block, taken.Format(exifTimeLayout)...)

	return append(block, 0)
}
