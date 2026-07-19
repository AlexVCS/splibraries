package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DonaldMurillo/gofastr/framework"
)

func testApp(t *testing.T) *framework.App {
	t.Helper()
	s, err := newSite()
	if err != nil {
		t.Fatal(err)
	}
	app := framework.NewApp(framework.WithConfig(framework.AppConfig{Name: "test"}))
	s.register(app)
	return app
}

func TestCoreRoutes(t *testing.T) {
	app := testApp(t)
	for _, path := range []string{"/", "/locations", "/locations/mirror-lake", "/events", "/resources", "/services", "/about/mission", "/help/faq", "/archive", "/search?q=printing"} {
		rec := httptest.NewRecorder()
		app.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: got %d", path, rec.Code)
		}
		if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-src") {
			t.Fatalf("%s: missing CSP", path)
		}
	}
}

func TestLegacyRedirects(t *testing.T) {
	app := testApp(t)
	for old, want := range legacyAliases() {
		rec := httptest.NewRecorder()
		app.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, old, nil))
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Fatalf("%s: got %d %q, want 301 %q", old, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}

func TestLegacyFormsAreGone(t *testing.T) {
	app := testApp(t)
	for _, path := range []string{"/cgibin/Contact_us.asp", "/cgibin/FOL_form.asp", "/cgibin/ILL_Request.asp"} {
		rec := httptest.NewRecorder()
		app.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader("name=Patron")))
		if rec.Code != http.StatusGone {
			t.Fatalf("%s: got %d", path, rec.Code)
		}
	}
}

func TestSearch(t *testing.T) {
	s, err := newSite()
	if err != nil {
		t.Fatal(err)
	}
	if got := s.search("Mirror Lake"); len(got) == 0 || got[0].URL != "/locations/mirror-lake" {
		t.Fatalf("unexpected results: %#v", got)
	}
	if got := s.search("x"); got != nil {
		t.Fatalf("short query should return nil")
	}
}

func TestNoRemotePhotos(t *testing.T) {
	for _, l := range locationCatalog() {
		if strings.HasPrefix(l.Image, "http") {
			t.Fatalf("remote image: %s", l.Image)
		}
	}
}
