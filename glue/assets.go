package main

// The game's images, fonts, shaders and sounds: from the binary when hog
// build or hog web put them in it (hog_embedded, set by the embed.go they
// write), and from the game's directory otherwise.

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

var hog_embedded fs.FS

// The name of the game's save directory (Hog.Filesystem).
var hog_identity = "hog"

func hog_setIdentity(name string) { hog_identity = name }

func hog_readAsset(name string) ([]byte, error) {
	if hog_embedded != nil {
		if b, err := fs.ReadFile(hog_embedded, path.Join("assets", filepath.ToSlash(name))); err == nil {
			return b, nil
		}
	}
	return os.ReadFile(name)
}
