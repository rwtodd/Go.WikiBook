// Mediawiki books, as I use them, have the following structure:
//
// The TOC page is generally the title of the book with the author in parens.
// e.g. "Housekeeping 101 (Clark)".  That TOC page will be in category "<subject> WikiBooks",
// where <subject> is the general area of knowledge for the book.
//
// The TOC page links to all the chapter pages.  Each chapter page generally is named as
// follows:  "<Chapter Title> (<ShortBookName>)", and is in a category matching the name of
// the TOC Page (so, for example, there is a "Category:Housekeeping 101 (Clark)" to match the
// TOC page).  That chapter category is in category "<subject> Text".
//
// For the bibles it's slightly different:  The TOC page is "<Full Name> (<Abbrev>)", in
// "Category:Bibles".  The chapters go in "Category:Bible Text (<Abbrev>)", which
// is in "Category:Bible Text".  But, generally, the bibles need custom code anyway, so
// that scheme won't be directly supported here.
package wikitoc

import (
	"bytes"
	"fmt"
	"iter"
	"strings"
	"text/template"
)

// --- Utility functions for Bibles ---

// Returns the conventional TOC Url for a bible in my mediawiki.
func MakeBibleTOCURL(fullName, abbrev string) string {
	return fmt.Sprintf("%s (%s)", fullName, abbrev)
}

// Returns the conventional TOC Category for bibles in my mediawiki.
func MakeBibleTOCCategory() string { return "Bibles" }

// Returns the conventional chapter URL for a bible chapter in my mediawiki,
// which looks like "Corinthians 3 (NKJV)", where the `name` is "Corinthians 3".
func MakeBibleChapterURL(name, abbrev string) string {
	return fmt.Sprintf("%s (%s)", name, abbrev)
}

// Returns the conventional Chapter Category name for chapters of bibles in my
// mediawiki.
func MakeBibleChapterCategory(abbrev string) string {
	return fmt.Sprintf("Bible Text (%s)", abbrev)
}

// -- Utility functions for Books ---

// MakeCategoryMarker formats a category marker for a mediawiki page.  This is the
// code that puts the page in the category.
func MakeCategoryMarker(catname string) string {
	return fmt.Sprintf("[[Category:%s]]", catname)
}

// MakeChapterURL takes a name, and adds the provided short-title to
// if in parenthesis.  This is the "standard" way I mark pages in
// mediawiki books, so this helper function may be useful to clients.
func MakeChapterURL(base, bookShortTitle string) string {
	return fmt.Sprintf("%s (%s)", base, bookShortTitle)
}

// Returns the conventional category for the TOC page for a wikibook in
// my mediawiki.
func MakeTOCCategory(subject string) string {
	return fmt.Sprintf("%s WikiBooks", subject)
}

// ShortenName takes a candidate name, and uses metrics to
// shorten it to around 20 characters.  This is a utilty function
// that's helpful for the kind of mediawiki content I want to make.
func ShortenName(candidate string) string {
	if len(candidate) > 20 {
		prefixes := []string{"A ", "An ", "The "}
		for _, pref := range prefixes {
			if strings.HasPrefix(candidate, pref) {
				candidate = candidate[len(pref):]
				break
			}
		}
		if len(candidate) > 20 {
			candidate = candidate[:18] + "&hellip;"
		}
	}
	return candidate
}

// --- Interface & Embedding ---

// ContentRenderer defines the interface for page generation so that clients can override
// aspects of the default if needed.
type ContentRenderer interface {
	Render(p *Page, book *Book, pageIdx int) string
	TOCLine(p *Page) string
	Contents(p *Page) string
	Postscript(p *Page) string
}

// DefaultContentRenderer provides the standard skeleton layout.
// Library consumers can embed this to only override any aspect of the rendering.
type DefaultContentRenderer struct{}

func (d DefaultContentRenderer) Contents(p *Page) string   { return "" }
func (d DefaultContentRenderer) Postscript(p *Page) string { return "" }
func (d DefaultContentRenderer) TOCLine(p *Page) string {
	return fmt.Sprintf("%s %s", p.TOCListMarks, p.MakeLink(p.DisplayName))
}
func (d DefaultContentRenderer) Render(p *Page, book *Book, pageIdx int) string {
	var nxt, prv *Page
	if pageIdx > 0 {
		prv = book.Pages[pageIdx-1]
	} else {
		prv = book.TOC
	}
	if pageIdx+1 < len(book.Pages) {
		nxt = book.Pages[pageIdx+1]
	} else {
		nxt = book.TOC
	}

	// We use a helper struct to pass calculated data to the template
	data := struct {
		*Book
		PrevLink        string
		NextLink        string
		NextDisplayLink string
		Contents        string
		Postscript      string
	}{
		Book:            book,
		PrevLink:        prv.MakeLink(prv.ShortName),
		NextLink:        nxt.MakeLink(nxt.ShortName),
		NextDisplayLink: nxt.MakeLink(nxt.DisplayName),
		Contents:        strings.TrimSpace(p.Renderer.Contents(p)),
		Postscript:      strings.TrimSpace(p.Renderer.Postscript(p)),
	}

	var buf bytes.Buffer
	// Executing the shared page template
	err := pageTmpl.Execute(&buf, data)
	if err != nil {
		return err.Error()
	}

	return buf.String()
}

// --- Templates ---

// Helper for templates: strings.ReplaceAll isn't a default template function
var funcMap = template.FuncMap{
	"replace": strings.ReplaceAll,
}

var (
	// pageTmpl uses {{ "{{" }} to produce literal MediaWiki braces.
	pageTmpl = template.Must(template.New("page").Funcs(funcMap).Parse(`{{ "{{" }}Generic WikiBook Nav
|1 = {{.Book.Title}}
|2 = {{.Book.TOC.MakeLink "Table of Contents"}}
|3 = {{.PrevLink}}
|4 = {{.NextLink}}
{{ "}}" }}
{{.Contents}}

&rarr; {{.NextDisplayLink}} &rarr;

{{if .Postscript}}{{.Postscript}}
{{end}}{{.Book.ChapterCategoryMark}}
`))

	tocTmpl = template.Must(template.New("toc").Funcs(funcMap).Parse(`; Title: {{.Title}}
; Author: {{or .Author "UNKNOWN!"}}
; Date: {{or .PubDate "UNKNOWN!"}}

[[File:{{replace .Title " " "_"}}_CoverImage.webp|thumb|Cover Image]]
== Contents ==
{{range .TOCEntries}}{{.}}
{{end}}
{{.TOCCategoryMark}}
`))
)

// --- Core Logic ---

type Page struct {
	URL          string
	DisplayName  string
	ShortName    string
	TOCListMarks string
	Attributes   map[string]string
	Renderer     ContentRenderer
}

func (p *Page) MakeLink(text string) string {
	if text == "" {
		return fmt.Sprintf("[[%s]]", p.URL)
	}
	return fmt.Sprintf("[[%s|%s]]", p.URL, text)
}

// MakeTOCString returns the default-styled table-of-contents entry for the page.
func (p *Page) MakeTOCString() string {
	return p.Renderer.TOCLine(p)
}

func (p *Page) MakeFileName() string {
	return strings.ReplaceAll(p.URL, " ", "_") + ".wikitext"
}

// --- Specialized TOC ---

type TOCDefaultRenderer struct {
	DefaultContentRenderer
}

// Render for TOC overrides the default page skeleton entirely.
func (t TOCDefaultRenderer) Render(p *Page, book *Book, pageIdx int) string {
	var buf bytes.Buffer
	err := tocTmpl.Execute(&buf, book)
	if err != nil {
		return err.Error()
	}
	return buf.String()
}

// --- Book Management ---
type Book struct {
	TOC                 *Page
	Title               string
	Author              string
	PubDate             string
	ChapterCategoryMark string
	TOCCategoryMark     string
	Pages               []*Page
	TOCEntries          []string
	uniqueURLs          map[string]bool
}

func NewBook(tocURL, navtitle, subject string) *Book {

	// parentCat represents the root category of the book
	toc := &Page{
		URL:         tocURL,
		ShortName:   "Contents",
		DisplayName: "Table of Contents",
		Renderer:    TOCDefaultRenderer{},
	}

	b := &Book{
		TOC:                 toc,
		Title:               navtitle,
		ChapterCategoryMark: MakeCategoryMarker(toc.URL),
		TOCCategoryMark:     MakeCategoryMarker(MakeTOCCategory(subject)),
		uniqueURLs:          make(map[string]bool),
	}

	b.uniqueURLs[tocURL] = true
	return b
}

// AddPage puts page `p` into the book, setting any missing defaults in the
// page as it goes.
func (b *Book) AddPage(p *Page) error {
	if p.URL == "" {
		return fmt.Errorf("Given a page at index %d with no URL!", len(b.Pages))
	}

	if b.uniqueURLs[p.URL] {
		return fmt.Errorf("Duplicate URL: <%s>", p.URL)
	} else {
		b.uniqueURLs[p.URL] = true
	}

	// Set defaults if they are not set...
	if p.DisplayName == "" {
		p.DisplayName = p.URL
	}
	if p.ShortName == "" {
		p.ShortName = ShortenName(p.DisplayName)
	}
	if p.Renderer == nil {
		p.Renderer = DefaultContentRenderer{}
	}
	if p.TOCListMarks == "" {
		p.TOCListMarks = "*"
	}

	b.Pages = append(b.Pages, p)
	b.TOCEntries = append(b.TOCEntries, p.MakeTOCString())
	return nil
}

// AddTOCString puts a raw string of mediawiki text into the TOC page. It
// has no other effect.
func (b *Book) AddTOCString(s string) {
	b.TOCEntries = append(b.TOCEntries, s)
}

// RenderTOC renders the content of the TOC
func (b *Book) RenderTOC() string {
	return b.TOC.Renderer.Render(b.TOC, b, -1)
}

// RenderedPages returns an iterator over pairs of pages and their rendered contents.
func (b *Book) RenderedPages() iter.Seq2[*Page, string] {
	return func(yield func(*Page, string) bool) {
		for idx, pg := range b.Pages {
			if !yield(pg, pg.Renderer.Render(pg, b, idx)) {
				return
			}
		}
	}
}
