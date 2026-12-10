package main

// Hog.Filesystem in a browser: the files a game keeps between runs are in
// the page's localStorage, under hog/IDENTITY/NAME.

import (
	"errors"
	"io/fs"
	"path"
	"syscall/js"
)

func hog_saveDirectory() string { return "hog/" + hog_identity }

func hog_savePath(name string) string { return path.Join(hog_saveDirectory(), path.Clean("/"+name)) }

// The page's localStorage; a page inside another (as itch.io's) may not be
// allowed to have one.
func hog_storage() (s js.Value, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("the browser does not let this page keep files")
		}
	}()
	s = js.Global().Get("localStorage")
	if !s.Truthy() {
		return s, errors.New("the browser does not let this page keep files")
	}
	return s, nil
}

// What cannot be kept is lost, rather than ending the game.
func hog_write(name, contents string) {
	defer func() {
		if recover() != nil {
			js.Global().Get("console").Call("warn", "Hog.Filesystem.write: "+name+" is not kept: the browser's storage is full")
		}
	}()
	if s, err := hog_storage(); err == nil {
		s.Call("setItem", hog_savePath(name), contents)
	}
}

func hog_read(name string) (string, error) {
	s, err := hog_storage()
	if err != nil {
		return "", &fs.PathError{Op: "open", Path: name, Err: err}
	}
	v := s.Call("getItem", hog_savePath(name))
	if v.IsNull() {
		return "", &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return v.String(), nil
}

func hog_exists(name string) bool {
	_, err := hog_read(name)
	return err == nil
}

func hog_remove(name string) {
	if s, err := hog_storage(); err == nil {
		s.Call("removeItem", hog_savePath(name))
	}
}
