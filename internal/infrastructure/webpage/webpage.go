package webpage

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

func Open(client *http.Client, url string) (io.ReadCloser, error) {
	return OpenWith(client, url, nil)
}

func OpenWith(client *http.Client, url string, header http.Header) (io.ReadCloser, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	maps.Copy(request.Header, header)
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return response.Body, nil
}

type Page struct {
	URL  *url.URL
	HTML string
	Doc  *goquery.Document
}

const maxPage = 3 << 20

// Many websites refuse programs that do not say what they are.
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

type Link struct {
	URL  *url.URL
	Text string
	Node *goquery.Selection
}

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
