package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"ok":true`) ||
		!strings.Contains(body, `"agente":"ara1472"`) || !strings.Contains(body, `"porta":14720`) {
		t.Fatal(body)
	}
}

func TestDemoAndObserve(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "D-1472") {
		t.Fatal("demo: " + rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"star":"X","period_days":4.2,"observations":[{"jd":2461000.5,"magnitude":8.4},{"jd":2461001.5,"magnitude":8.8},{"jd":2461002.5,"magnitude":8.4}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/observe", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"period_source":"known"`) {
		t.Fatal("observe: " + rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/observe", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/observe", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET observe should 405")
	}
}

// Trilingual: page carries en/pt/es dictionaries with identical key sets,
// a visible selector and saved preference; the 3 READMEs exist and link.
func TestTrilingualPage(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1472-lang", "#fde68a"} {
		if !strings.Contains(html, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	keyRe := regexp.MustCompile(`(?m)(?:^|[,{])\s*([a-z_]+):"`)
	sets := map[string]map[string]bool{}
	for _, lang := range []string{"en", "pt", "es"} {
		start := strings.Index(html, "\n"+lang+":{")
		if start < 0 {
			t.Fatalf("dictionary %s not found", lang)
		}
		seg := html[start:]
		// Dictionary values contain JSON examples with "}", so bound the
		// segment by the next dictionary / the end of the I18N literal.
		end := len(seg)
		for _, marker := range []string{"\npt:{", "\nes:{", "}};"} {
			if i := strings.Index(seg[1:], marker); i >= 0 && i+1 < end {
				end = i + 1
			}
		}
		seg = seg[:end]
		sets[lang] = map[string]bool{}
		for _, m := range keyRe.FindAllStringSubmatch(seg, -1) {
			sets[lang][m[1]] = true
		}
		if len(sets[lang]) < 15 {
			t.Fatalf("dictionary %s too small: %d keys", lang, len(sets[lang]))
		}
	}
	for k := range sets["en"] {
		if !sets["pt"][k] || !sets["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(sets["en"]) != len(sets["pt"]) || len(sets["en"]) != len(sets["es"]) {
		t.Fatalf("key counts differ: en=%d pt=%d es=%d", len(sets["en"]), len(sets["pt"]), len(sets["es"]))
	}
}

func TestTrilingualReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		s := string(raw)
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(s, link) {
				t.Fatalf("%s missing link to %s", f, link)
			}
		}
	}
}
