package main

import (
	_ "embed"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

//go:embed template.html
var directoryHTML string

var tmpl = template.Must(template.New("dir").
	Funcs(template.FuncMap{"escapedPath": func(p string) string {
		// according to https://github.com/golang/go/issues/38837
		// you can leave all the path escaping to the end, which is cute.
		u := url.URL{Path: p}
		return u.EscapedPath()
	}}).
	Parse(directoryHTML))

type directoryPage struct {
	Path   string
	Parent string
	Dirs   []string
	Images []string
	Files  []string
}

func directoryHandler(base string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestedPath := filepath.Clean(r.URL.Path)

		fsPath := filepath.Join(base, requestedPath)

		// serve real files directly
		if fileExists(fsPath) && !isDir(fsPath) {
			http.ServeFile(w, r, fsPath)
			return
		}
		if fileExists(fsPath + "/index.html") {
			http.ServeFile(w, r, fsPath+"/index.html")
			return
		}
		if fileExists(fsPath + "/index.htm") {
			http.ServeFile(w, r, fsPath+"/index.htm")
			return
		}

		// render the directory otherwise
		entries, err := os.ReadDir(fsPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		// we dont need a full dfs/bfs search because the url request
		// worries about that for us
		// btw its already sorted https://gohugo.io/functions/os/readdir/
		var dirs, images, files []string
		for _, e := range entries {
			name := e.Name()
			relativePath := filepath.Join(requestedPath, name)
			if e.IsDir() {
				dirs = append(dirs, relativePath)
			} else {
				ext := strings.ToLower(filepath.Ext(name))
				if isImage(ext) {
					images = append(images, relativePath)
				} else {
					files = append(files, relativePath)
				}
			}
		}

		// build parent directory link
		var parent string
		if requestedPath != "/" {
			parent = filepath.Dir(requestedPath)
			if parent == "." {
				parent = "/"
			}
		}

		data := directoryPage{
			Path:   requestedPath,
			Parent: parent,
			Dirs:   dirs,
			Images: images,
			Files:  files,
		}

		tmpl.Execute(w, data)
	}
}

// helper funcs
func isImage(ext string) bool {
	switch ext {
	// NOTE: heic is a garbage file format but i keep it in here anyway in case
	//       your firefox extension supports rendering it
	// TODO: could add all sensible image formats here
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".exif", ".heic":
		return true
	}
	return false
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}
