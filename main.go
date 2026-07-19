package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/DonaldMurillo/gofastr/core/static"
	"github.com/DonaldMurillo/gofastr/framework"
)

//go:embed templates web
var embedded embed.FS

type Link struct {
	Name, Description, URL, Note string
}

type Section struct {
	Title, Body string
	Links       []Link
}

type Page struct {
	Path, Title, Kicker, Summary, Source string
	Sections                             []Section
	DisplayOnly                          bool
}

type Location struct {
	Slug, Name, ShortName, Address, Phone, Image string
	LibCalID                                     int
}

type Document struct {
	Title, Path, Category string
}

type SearchResult struct {
	Title, Summary, URL, Type string
}

type View struct {
	Kind, Title, Description, Path, Query string
	Page                                  *Page
	Location                              *Location
	Locations                             []Location
	Resources, Services                   []Link
	Documents                             []Document
	Results                               []SearchResult
	Year                                  int
}

type Site struct {
	templates *template.Template
	pages     map[string]Page
	aliases   map[string]string
	locations []Location
	resources []Link
	services  []Link
	documents []Document
}

func main() {
	site, err := newSite()
	if err != nil {
		log.Fatal(err)
	}
	app := framework.NewApp(framework.WithConfig(framework.AppConfig{Name: "St. Petersburg Library System"}))
	site.register(app)
	log.Printf("St. Petersburg Library System listening on %s", listenAddr())
	if err := app.Start(listenAddr()); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func newSite() (*Site, error) {
	t, err := template.New("site.html").Funcs(template.FuncMap{
		"lower":    strings.ToLower,
		"contains": strings.Contains,
	}).ParseFS(embedded, "templates/*.html")
	if err != nil {
		return nil, err
	}
	webFS, err := fs.Sub(embedded, "web")
	if err != nil {
		return nil, err
	}
	s := &Site{
		templates: t,
		pages:     pageCatalog(),
		aliases:   legacyAliases(),
		locations: locationCatalog(),
		resources: resourceCatalog(),
		services:  serviceCatalog(),
	}
	s.documents = documentCatalog(webFS)
	return s, nil
}

func (s *Site) register(app *framework.App) {
	r := app.Router()
	r.Get("/", http.HandlerFunc(s.home))
	r.Get("/locations", http.HandlerFunc(s.locationsIndex))
	for i := range s.locations {
		loc := s.locations[i]
		r.Get("/locations/"+loc.Slug, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s.render(w, http.StatusOK, View{Kind: "location", Title: loc.Name, Description: loc.Address, Path: r.URL.Path, Location: &loc})
		}))
	}
	r.Get("/resources", http.HandlerFunc(s.resourcesPage))
	r.Get("/services", http.HandlerFunc(s.servicesPage))
	r.Get("/archive", http.HandlerFunc(s.archivePage))
	r.Get("/search", http.HandlerFunc(s.searchPage))
	for path, page := range s.pages {
		p := page
		r.Get(path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s.render(w, http.StatusOK, View{Kind: "page", Title: p.Title, Description: p.Summary, Path: r.URL.Path, Page: &p})
		}))
	}
	for old, target := range s.aliases {
		destination := target
		r.Get(old, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, destination, http.StatusMovedPermanently)
		}))
	}
	for _, old := range []string{"/cgibin/Contact_us.asp", "/cgibin/FOL_form.asp", "/cgibin/ILL_Request.asp"} {
		r.Get(old, http.HandlerFunc(s.gone))
		r.Post(old, http.HandlerFunc(s.gone))
	}
	r.Get("/sitemap.xml", http.HandlerFunc(s.sitemap))
	webFS, _ := fs.Sub(embedded, "web")
	assetsFS, _ := fs.Sub(webFS, "assets")
	pdfFS, _ := fs.Sub(webFS, "pdf")
	assetsHandler := static.Handler(static.Config{FS: assetsFS, Prefix: "/assets", MaxAge: 30 * 24 * time.Hour})
	pdfHandler := static.Handler(static.Config{FS: pdfFS, Prefix: "/pdf", MaxAge: 24 * time.Hour})
	r.Get("/assets/{path...}", assetsHandler)
	r.Get("/pdf/{path...}", pdfHandler)
	rootFiles := static.Handler(static.Config{FS: webFS, MaxAge: 24 * time.Hour})
	r.Get("/favicon.ico", rootFiles)
	r.Get("/robots.txt", rootFiles)
}

func (s *Site) home(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, View{Kind: "home", Title: "Inform. Connect. Empower.", Description: "Discover seven neighborhood libraries, digital collections, research tools, and services across St. Petersburg.", Path: "/"})
}

func (s *Site) locationsIndex(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, View{Kind: "locations", Title: "Seven libraries. One city.", Description: "Find addresses, phone numbers, live hours, and services for every St. Petersburg library.", Path: r.URL.Path})
}

func (s *Site) resourcesPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, View{Kind: "directory", Title: "Research, read, watch, learn", Description: "Digital collections, databases, newspapers, language learning, and more—available with your library card.", Path: r.URL.Path, Resources: s.resources})
}

func (s *Site) servicesPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, View{Kind: "directory", Title: "Library services", Description: "Practical help for learning, research, technology, accessibility, and community connection.", Path: r.URL.Path, Services: s.services})
}

func (s *Site) archivePage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, View{Kind: "archive", Title: "Public document archive", Description: fmt.Sprintf("Browse %d working public documents preserved from the legacy library site.", len(s.documents)), Path: r.URL.Path, Documents: s.documents})
}

func (s *Site) searchPage(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	results := s.search(q)
	s.render(w, http.StatusOK, View{Kind: "search", Title: "Search the library site", Description: "Search locations, services, resources, and public information.", Path: r.URL.Path, Query: q, Results: results})
}

func (s *Site) search(q string) []SearchResult {
	if len([]rune(strings.TrimSpace(q))) < 2 {
		return nil
	}
	needle := strings.ToLower(q)
	results := make([]SearchResult, 0)
	for path, p := range s.pages {
		if strings.Contains(strings.ToLower(p.Title+" "+p.Summary), needle) {
			results = append(results, SearchResult{p.Title, p.Summary, path, "Page"})
		}
	}
	for _, l := range s.locations {
		if strings.Contains(strings.ToLower(l.Name+" "+l.Address), needle) {
			results = append(results, SearchResult{l.Name, l.Address + " · " + l.Phone, "/locations/" + l.Slug, "Location"})
		}
	}
	for _, item := range append(append([]Link{}, s.resources...), s.services...) {
		if strings.Contains(strings.ToLower(item.Name+" "+item.Description), needle) {
			results = append(results, SearchResult{item.Name, item.Description, item.URL, "Resource"})
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Title < results[j].Title })
	if len(results) > 30 {
		results = results[:30]
	}
	return results
}

func (s *Site) render(w http.ResponseWriter, status int, view View) {
	view.Locations = s.locations
	view.Year = time.Now().Year()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; frame-src https://api3.libcal.com https://splibraries.libcal.com; connect-src 'self'; font-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	if err := s.templates.ExecuteTemplate(w, "site.html", view); err != nil {
		log.Printf("render: %v", err)
	}
}

func (s *Site) gone(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusGone)
	_, _ = w.Write([]byte("This legacy form endpoint is no longer available. No information was submitted.\n"))
}

func (s *Site) sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	base := "https://splibraries-alexvcs.onrender.com"
	paths := []string{"/", "/locations", "/resources", "/services", "/events", "/archive"}
	for p := range s.pages {
		paths = append(paths, p)
	}
	for _, l := range s.locations {
		paths = append(paths, "/locations/"+l.Slug)
	}
	sort.Strings(paths)
	fmt.Fprintln(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintln(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, p := range paths {
		fmt.Fprintf(w, "  <url><loc>%s%s</loc></url>\n", base, p)
	}
	fmt.Fprintln(w, `</urlset>`)
}

func documentCatalog(fsys fs.FS) []Document {
	var docs []Document
	_ = fs.WalkDir(fsys, "pdf", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".pdf") {
			return nil
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		name = strings.NewReplacer("%20", " ", "_", " ", "-", " ").Replace(name)
		docs = append(docs, Document{Title: strings.TrimSpace(name), Path: "/" + path, Category: filepath.Base(filepath.Dir(path))})
		return nil
	})
	sort.Slice(docs, func(i, j int) bool { return strings.ToLower(docs[i].Title) < strings.ToLower(docs[j].Title) })
	return docs
}

func listenAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		return ":8080"
	}
	if strings.Contains(port, ":") {
		return port
	}
	return ":" + port
}
