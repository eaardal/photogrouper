package media_test

import (
	"testing"

	"github.com/eaardal/photogrouper/internal/media"
	"github.com/stretchr/testify/assert"
)

func TestIsPhoto(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     bool
	}{
		{"lowercase jpg", "holiday.jpg", true},
		{"uppercase extension", "HOLIDAY.JPG", true},
		{"mixed case extension", "Holiday.JpEg", true},
		{"heic from an iphone", "IMG_1234.heic", true},
		{"png screenshot", "screenshot.png", true},
		{"tiff scan", "scan.tiff", true},
		{"adobe raw", "shot.dng", true},
		{"canon raw", "shot.CR2", true},
		{"sony raw", "shot.arw", true},
		{"video is not a photo", "clip.mov", false},
		{"text file", "notes.txt", false},
		{"no extension at all", "README", false},
		{"macos metadata file", ".DS_Store", false},
		{"apple double resource fork", "._IMG_1234.jpg", false},
		{"hidden file with photo extension", ".hidden.jpg", false},
		{"empty name", "", false},
		{"bare extension", ".jpg", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, media.IsPhoto(tt.filename))
		})
	}
}
