package webpage

import (
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"time"
)

// Entry is a page in a sitemap, or another sitemap.
type Entry struct {
	Address   string
	Changed   time.Time // zero when unknown
	IsSitemap bool
}

const maxEntries = 20_000

// ReadSitemap reads one entry at a time, because a sitemap can have many thousands of pages.
func ReadSitemap(client *http.Client, address string) ([]Entry, error) {
	body, err := Open(client, address)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return parseSitemap(io.LimitReader(body, maxPage))
}

func parseSitemap(content io.Reader) ([]Entry, error) {
	decoder := xml.NewDecoder(content)
	var entries []Entry
	for len(entries) < maxEntries {
		token, err := decoder.Token()
		if err != nil {
			return entries, nil //nolint:nilerr // the end, or a sitemap that is cut off: what came before is good
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "url" && start.Name.Local != "sitemap" {
			continue
		}
		var entry struct {
			Address string `xml:"loc"`
			Changed string `xml:"lastmod"`
		}
		if err := decoder.DecodeElement(&entry, &start); err != nil {
			return entries, nil //nolint:nilerr // see above
		}
		day := strings.TrimSpace(entry.Changed)
		changed, _ := time.Parse(time.DateOnly, day[:min(len(day), len(time.DateOnly))])
		entries = append(entries, Entry{strings.TrimSpace(entry.Address), changed, start.Name.Local == "sitemap"})
	}
	return entries, nil
}
