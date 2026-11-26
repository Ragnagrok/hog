package main

// Hog.Filesystem: files a game keeps between runs, as love.filesystem's
// save directory: one directory per game, named by its identity, in the
// user's data directory (~/.local/share/hog/IDENTITY on Linux).

import (
	"os"
	"path/filepath"
)

var hog_identity = "hog"

func hog_saveDirectory() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(home, ".local", "share")
		} else {
			base = os.TempDir()
		}
	}
	return filepath.Join(base, "hog", hog_identity)
}

// A name inside the save directory: rooted and cleaned first, a path
// cannot climb out of it ("../x" is "/x").
func hog_savePath(name string) string {
	return filepath.Join(hog_saveDirectory(), filepath.Clean("/"+name))
}

func hog_write(name, contents string) {
	p := hog_savePath(name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		panic("Hog.Filesystem.write: " + err.Error())
	}
	if err := os.WriteFile(p, []byte(contents), 0o644); err != nil {
		panic("Hog.Filesystem.write: " + err.Error())
	}
}

func hog_read(name string) (string, error) {
	b, err := os.ReadFile(hog_savePath(name))
	return string(b), err
}

func hog_exists(name string) bool {
	_, err := os.Stat(hog_savePath(name))
	return err == nil
}

func hog_remove(name string) { _ = os.Remove(hog_savePath(name)) }

func hog_setIdentity(name string) { hog_identity = name }
