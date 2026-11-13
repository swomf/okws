package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

//go:embed template.html
var directoryHTML string

var tmpl = template.Must(template.New("dir").
	Funcs(template.FuncMap{
		"base": filepath.Base,
		"escapedPath": func(p string) string {
			// according to https://github.com/golang/go/issues/38837
			// you can leave all the path escaping to the end, which is cute.
			u := url.URL{Path: p}
			return u.EscapedPath()
		},
	}).
	Parse(directoryHTML))

type directoryPage struct {
	Title          string
	SlugZonePDFURL string   // please
	SlugZone       bool     // please
	SlugPapers     []string // please
	Path           string
	Parent         string
	Dirs           []string
	Images         []string
	Files          []string
}

func directoryHandler(base string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := directoryPage{}
		page.Path = filepath.Clean(r.URL.Path)
		page.Title = page.Path

		fsPath := filepath.Join(base, page.Path)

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
		dirEntries, err := os.ReadDir(fsPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		// set parent directory link
		if page.Path != "/" {
			page.Parent = filepath.Dir(page.Path)
			if page.Parent == "." {
				page.Parent = "/"
			}
		}

		// if we see raw.pdf in the current dir, then we assume it's time to pdf-view.
		// it would be safer to check the parent dir to ensure slugzoneness but idrc.
		if isRegularFile(filepath.Join(fsPath, "raw.pdf")) {
			page.Title = filepath.Base(filepath.Clean(fsPath))
			page.SlugZonePDFURL = filepath.Join(page.Path, "raw.pdf")
			submitDirectoryHTMLPage(w, page)
			return
		}

		for _, e := range dirEntries {
			name := e.Name()
			relativePath := filepath.Join(page.Path, name)
			if e.IsDir() {
				page.Dirs = append(page.Dirs, relativePath)
				if isRegularFile(filepath.Join(fsPath, name, "raw.pdf")) {
					page.SlugPapers = append(page.SlugPapers, relativePath)
				}
			} else {
				if isImage(name) {
					page.Images = append(page.Images, relativePath)
				} else {
					page.Files = append(page.Files, relativePath)
				}
			}
		}

		page.SlugZone = len(page.SlugPapers) == len(page.Dirs) && len(page.Dirs) > 0

		submitDirectoryHTMLPage(w, page)
	}
}

func submitDirectoryHTMLPage(w http.ResponseWriter, data directoryPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("render directory %q: %v", data.Path, err)
	}
}

// helper funcs
func isImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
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

func isRegularFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}
