// Serves a directory on this machine only, for hog serve.
package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	dir, addr := os.Args[1], "localhost:"+os.Args[2]
	fmt.Println("http://" + addr)
	files := http.FileServer(http.Dir(dir))
	err := http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// a game just built is not the one the browser has
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	}))
	fmt.Fprintln(os.Stderr, "hog:", err)
	os.Exit(1)
}
