// Package webpage reads pages from the internet.
package webpage

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Open asks for a page and gives an error for anything but 200 OK.
func Open(client *http.Client, url string) (io.ReadCloser, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return response.Body, nil
}

// Page is a web page that was read.
type Page struct {
	URL  *url.URL // after redirects
	HTML string
	Doc  *goquery.Document
}

const maxPage = 3 << 20 // 3 MB: more than any normal page

// Read gets a web page and its links. Many websites refuse programs that do not say
// what they are, so it sends a name.
func Read(client *http.Client, address string) (*Page, error) {
	request, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (compatible; job-finder)")
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", address, response.Status)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxPage))
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(content)))
	if err != nil {
		return nil, err
	}
	return &Page{URL: response.Request.URL, HTML: string(content), Doc: doc}, nil
}

// Link is a link on a page, with its full address.
type Link struct {
	URL  *url.URL
	Text string
	Node *goquery.Selection
}

// Links returns the links to other web pages.
func (page *Page) Links() []Link {
	var links []Link
	page.Doc.Find("a[href]").Each(func(_ int, node *goquery.Selection) {
		address, err := page.URL.Parse(strings.TrimSpace(node.AttrOr("href", "")))
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") {
			return
		}
		address.Fragment = ""
		links = append(links, Link{URL: address, Text: Clean(node), Node: node})
	})
	return links
}

// Clean returns the text with single spaces, also between the elements:
// "<b>Engineer</b><i>Utrecht</i>" must not become "EngineerUtrecht".
func Clean(selection *goquery.Selection) string {
	var parts []string
	for _, node := range selection.Nodes {
		for child := range node.Descendants() {
			if child.Type == html.TextNode {
				parts = append(parts, strings.Fields(child.Data)...)
			}
		}
	}
	return strings.Join(parts, " ")
}
