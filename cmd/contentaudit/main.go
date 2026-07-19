// Command contentaudit records the provenance and integrity of preserved
// public documents and library-owned image assets. It does not fetch or
// modify source material; it inventories files already reviewed for inclusion.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type record struct {
	SourceURL  string `json:"source_url"`
	LocalPath  string `json:"local_path"`
	SHA256     string `json:"sha256"`
	Size       int64  `json:"size"`
	FetchedAt  string `json:"fetched_at"`
	MediaClass string `json:"media_class"`
}

func main() {
	out := flag.String("out", "content/source-manifest.json", "manifest destination")
	flag.Parse()
	var records []record
	for _, root := range []string{"web/pdf", "web/assets/images"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			info, err := d.Info()
			if err != nil {
				return err
			}
			class := "document"
			sourcePath := strings.TrimPrefix(filepath.ToSlash(path), "web/")
			if strings.HasPrefix(sourcePath, "assets/images/") {
				class = "library image"
				sourcePath = imageSource(filepath.Base(sourcePath))
			}
			u := &url.URL{Scheme: "https", Host: "splibraries.org", Path: "/" + sourcePath}
			records = append(records, record{SourceURL: u.String(), LocalPath: filepath.ToSlash(path), SHA256: hex.EncodeToString(sum[:]), Size: info.Size(), FetchedAt: time.Now().UTC().Format("2006-01-02"), MediaClass: class})
			return nil
		})
		if err != nil {
			log.Fatal(err)
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].LocalPath < records[j].LocalPath })
	b, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, append(b, '\n'), 0644); err != nil {
		log.Fatal(err)
	}
}

func imageSource(name string) string {
	return map[string]string{
		"library-logo.png": "images/StPeteLibraryLogo-Web Banner.png",
		"main.jpg":         "images/library-mouseover/Main.jpg",
		"childs-park.jpg":  "images/library-mouseover/Childs.jpg",
		"johnson.jpg":      "images/library-mouseover/Johnson.jpg",
		"mirror-lake.jpg":  "images/library-mouseover/MirrorLake.jpg",
		"north.jpg":        "images/library-mouseover/NorthBranch.jpg",
		"south.jpg":        "images/library-mouseover/SouthBranch.jpg",
		"west.jpg":         "images/library-mouseover/west.jpg",
	}[name]
}
