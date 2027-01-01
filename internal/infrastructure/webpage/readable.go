package webpage

import (
	"encoding/json"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const notForReading = "script, style, noscript, template, svg, iframe, nav, header, footer, form select"

// enoughToRead is more than a page has that only says that it needs JavaScript.
const enoughToRead = 300

// JobText is what a person reads on the page of a job, with each paragraph on its own line. It is empty
// when there is too little. Pages that need JavaScript often still have the job in data for search engines.
func JobText(page *Page) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page.HTML))
	if err != nil {
		return "", err
	}
	texts := []string{postingIn(doc)}
	doc.Find(notForReading).Remove()
	texts = append(texts, linesIn(doc.Find("main").First()), linesIn(doc.Find("body")))
	for _, text := range texts {
		if len(text) >= enoughToRead {
			return text, nil
		}
	}
	return "", nil
}

func postingIn(doc *goquery.Document) string {
	for _, script := range doc.Find(`script[type="application/ld+json"]`).EachIter() {
		var posting struct {
			Type        string `json:"@type"`
			Description string `json:"description"`
		}
		if json.Unmarshal([]byte(script.Text()), &posting) != nil || posting.Type != "JobPosting" {
			continue
		}
		description, err := goquery.NewDocumentFromReader(strings.NewReader(html.UnescapeString(posting.Description)))
		if err == nil {
			return linesIn(description.Find("body"))
		}
	}
	return ""
}

func linesIn(part *goquery.Selection) string {
	var found paragraphs
	for _, root := range part.Nodes {
		for node := range root.Descendants() {
			if node.Type == html.TextNode {
				found.add(blockAround(node), strings.Join(strings.Fields(node.Data), " "))
			}
		}
	}
	return strings.Join(found.lines, "\n")
}

type paragraphs struct {
	lines []string
	last  *html.Node
}

func (p *paragraphs) add(block *html.Node, words string) {
	switch {
	case words == "":
	case block == p.last && len(p.lines) > 0:
		p.lines[len(p.lines)-1] += " " + words
	default:
		p.lines, p.last = append(p.lines, words), block
	}
}

func blockAround(node *html.Node) *html.Node {
	for parent := range node.Ancestors() {
		switch parent.DataAtom {
		case atom.A, atom.B, atom.Strong, atom.I, atom.Em, atom.Span, atom.U, atom.Small:
			continue
		}
		return parent
	}
	return nil
}
