//go:build !darwin || !lectureframe_bundle

package resources

import "embed"

// Standalone binaries, go run and tests do not need an app bundle.
//
//go:embed frame-day.png frame-night.png
var artwork embed.FS

func ReadArtwork(name string) ([]byte, error) {
	return artwork.ReadFile(name)
}
