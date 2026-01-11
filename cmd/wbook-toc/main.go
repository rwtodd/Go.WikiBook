package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/rwtodd/Go.WikiBook/xml"
)

func main() {
	writeTOC := flag.Bool("t", false, "create the TOC file")
	writeSkels := flag.Bool("s", false, "create the skeleton files")
	printExample := flag.Bool("xml", false, "print example XML")
	flag.Parse()

	if *printExample {
		fmt.Println(xml.ExampleXML)
		return
	}

	infile := flag.Arg(0)
	if infile == "" {
		log.Fatalln("usage: wbook-toc [-s|-t] <input-xml>")
	}

	indata, err := os.ReadFile(infile)
	if err != nil {
		log.Fatalln(err)
	}

	b, err := xml.NewBookFromXML(indata)
	if err != nil {
		log.Fatal(err)
	}

	if *writeTOC {
		os.WriteFile(b.TOC.MakeFileName(), []byte(b.RenderTOC()), 0644)
	}

	if *writeSkels {
		for page, content := range b.RenderedPages() {
			os.WriteFile(page.MakeFileName(), []byte(content), 0644)
		}
	}
}
