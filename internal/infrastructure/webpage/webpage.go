package webpage

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"runtime"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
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

// Page is what is useful of a page. The parsed page itself is many times larger, so that is not kept.
type Page struct {
	URL     *url.URL
	HTML    string
	Title   string
	Heading string // the largest one
	Text    string
	Links   []Link
}

type Link struct {
	URL     *url.URL
	Text    string
	Heading string // inside the link
	Item    Item
}

// Item is the part of a list that a link is in, such as the card of a job.
type Item struct {
	Text    string // empty when it is too long to be about one link
	Heading string
	Links   int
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
	return Parse(response.Request.URL, string(content))
}

// A page that is being parsed takes many times its own size, and more at once than there are
// processors is not faster.
var parsing = make(chan struct{}, runtime.GOMAXPROCS(0))

func Parse(address *url.URL, content string) (*Page, error) {
	parsing <- struct{}{}
	defer func() { <-parsing }()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(content))
	if err != nil {
		return nil, err
	}
	return &Page{
		URL: address, HTML: content, Links: linksIn(doc, address),
		Title: textOfFirst(doc, "title"), Heading: textOfFirst(doc, "h1"), Text: strings.Join(strings.Fields(doc.Text()), " "),
	}, nil
}

func textOfFirst(doc *goquery.Document, tag string) string {
	return strings.Join(strings.Fields(doc.Find(tag).First().Text()), " ")
}

const longestItem = 400

func linksIn(doc *goquery.Document, page *url.URL) []Link {
	var links []Link
	items := map[*html.Node]Item{} // many links can be in the same one
	known := map[string]bool{}
	for _, node := range doc.Find("a[href]").Nodes {
		address, err := page.Parse(strings.TrimSpace(hrefOf(node)))
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") {
			continue
		}
		address.Fragment = ""
		link := Link{URL: address, Text: textOf(node), Heading: headingIn(node), Item: itemAround(node, items)}
		if key := address.String() + " " + link.Text + " " + link.Item.Text; !known[key] {
			known[key] = true
			links = append(links, link)
		}
	}
	return links
}

func hrefOf(link *html.Node) string {
	for _, attribute := range link.Attr {
		if attribute.Key == "href" {
			return attribute.Val
		}
	}
	return ""
}

func itemAround(link *html.Node, known map[*html.Node]Item) Item {
	for node := range link.Ancestors() {
		if node.DataAtom != atom.Li && node.DataAtom != atom.Article && node.DataAtom != atom.Tr {
			continue
		}
		if _, isKnown := known[node]; !isKnown {
			known[node] = itemOf(node)
		}
		return known[node]
	}
	return Item{}
}

func itemOf(node *html.Node) Item {
	item := Item{Text: textOf(node), Heading: headingIn(node)}
	for inside := range node.Descendants() {
		if inside.DataAtom == atom.A && hrefOf(inside) != "" {
			item.Links++
		}
	}
	if len(item.Text) >= longestItem {
		item.Text = ""
	}
	return item
}

// headingIn is the first one with h1 to h5.
func headingIn(node *html.Node) string {
	for inside := range node.Descendants() {
		switch inside.DataAtom {
		case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5:
			return textOf(inside)
		}
	}
	return ""
}

func textOf(node *html.Node) string {
	var parts []string
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			parts = append(parts, strings.Fields(child.Data)...)
		}
	}
	return strings.Join(parts, " ")
}
