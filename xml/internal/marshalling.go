package internal

import "encoding/xml"

type Book struct {
	XMLName xml.Name `xml:"book"`
	URL     string   `xml:"url,attr"`
	Subject string   `xml:"subject,attr"`
	Title   Title    `xml:"title"`
	Author  string   `xml:"author"`
	Date    string   `xml:"date"`

	// We wrap the slice in a struct to handle the <chapters> container
	Chapters struct {
		Items []ChapterItem `xml:",any"`
	} `xml:"chapters"`
}

type Title struct {
	Short string `xml:"short,attr"`
	Text  string `xml:",chardata"`
}

type ChapterItem struct {
	// We use a custom unmarshal to distinguish <raw> vs <c>
	XMLName xml.Name
	Short   string     `xml:"short,attr"`
	URL     string     `xml:"url,attr"`
	Attrs   []xml.Attr `xml:",any,attr"`
	Text    string     `xml:",chardata"` // chapter title text, raw text
}

func (ci *ChapterItem) IsRaw() bool {
	return ci.XMLName.Local == "raw"
}

func (ci *ChapterItem) IsChapter() bool {
	return ci.XMLName.Local == "c"
}

func (ci *ChapterItem) ExtraAttrs() map[string]string {
	if len(ci.Attrs) == 0 {
		return nil
	}
	m := make(map[string]string)
	for _, attr := range ci.Attrs {
		m[attr.Name.Local] = attr.Value
	}
	return m
}
