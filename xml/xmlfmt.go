package xml

import (
	"encoding/xml"
	"strings"

	"github.com/rwtodd/Go.WikiBook/wikitoc"
	"github.com/rwtodd/Go.WikiBook/xml/internal"
)

const (
	ExampleXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<book url="Gone with the Wind (Mitchell)" subject="Historical Fiction">
  <!-- the table of contents will be at book's "url", in a category named "subject" WikiBooks -->
  <title short="GwtW">Gone with the Wind</title>
  <!-- "short" is optional, defaults to title, and is tacked on to every chapter page URL by default -->
  <author></author>
  <date></date>
  <chapters>
    <!-- chapters is a list of raw or c elements listing all the chapters and any interspersed raw text -->
    <raw>???</raw>
    <c short="???" url="???">???</c> 
	<!-- "short" and "url" are optional, if they can be derived from the c-element text -->
	<!-- the c-element text can be preceeded by mediawiki list markers to indicate the list level -->
	<!-- the c-element text can have a subset of the text in square brackets to indicate the short name -->
  </chapters>
</book>`
)

// Takes xml bytes in `xmldata` and returns the resulting parsed `wikitoc.Book`, or an error if
// there was trouble.
func NewBookFromXML(xmldata []byte) (*wikitoc.Book, error) {

	var xmlstruct internal.Book
	err := xml.Unmarshal(xmldata, &xmlstruct)
	if err != nil {
		return nil, err
	}

	shortTitle := xmlstruct.Title.Short
	if shortTitle == "" {
		shortTitle = xmlstruct.Title.Text
	}

	book := wikitoc.NewBook(xmlstruct.URL, xmlstruct.Title.Text, xmlstruct.Subject)
	book.Author = xmlstruct.Author
	book.PubDate = xmlstruct.Date

	// add the chapters and raw text...
	for _, chap := range xmlstruct.Chapters.Items {
		if chap.IsRaw() {
			book.AddTOCString(chap.Text)
		} else {
			page := &wikitoc.Page{}

			// we need to do some massaging of the chapter data here...
			chap.Text = strings.TrimSpace(chap.Text)
			chap.Short = strings.TrimSpace(chap.Short)
			chap.URL = strings.TrimSpace(chap.URL)
			displayText := strings.TrimLeft(chap.Text, "*#;")
			if len(displayText) < len(chap.Text) {
				page.TOCListMarks = chap.Text[:len(chap.Text)-len(displayText)]
				displayText = strings.TrimSpace(displayText) // there might also be spaces after the list-marks
			}
			if chap.Short == "" {
				// look for bracketed text inside `displayText`
				if start := strings.Index(displayText, "["); start >= 0 {
					if end := strings.Index(displayText[start:], "]"); end > 0 {
						end += start
						page.ShortName = strings.TrimSpace(displayText[start+1 : end])
						displayText = displayText[:start] + displayText[start+1:end] + displayText[end+1:]
					}
				}
				if page.ShortName == "" {
					// we failed to find bracketed text, or it was empty...
					page.ShortName = wikitoc.ShortenName(displayText)
				}
			} else {
				page.ShortName = chap.Short
			}
			if chap.URL == "" {
				chap.URL = displayText
			}
			page.URL = wikitoc.MakeChapterURL(chap.URL, shortTitle)
			page.DisplayName = displayText
			page.Attributes = chap.ExtraAttrs()
			book.AddPage(page)
		}
	}

	return book, nil
}
