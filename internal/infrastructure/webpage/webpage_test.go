package webpage

import (
	"net/url"
	"strings"
	"testing"
)

func parse(t *testing.T, html string) *Page {
	t.Helper()
	page, err := Parse(&url.URL{Scheme: "https", Host: "example.com", Path: "/jobs/"}, html)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func TestParseKeepsTheTitleAndTheText(t *testing.T) {
	page := parse(t, `<title> Our  jobs </title><p>Work <b>here</b></p>`)
	if page.Title != "Our jobs" || page.Text != "Our jobs Work here" {
		t.Errorf("got %q and %q", page.Title, page.Text)
	}
}

func TestParseKeepsWhatIsAroundALink(t *testing.T) {
	page := parse(t, `<li><h3>Developer</h3> Delft <a href="1#top">Read more</a></li>`)
	if len(page.Links) != 1 {
		t.Fatalf("got %+v", page.Links)
	}
	link := page.Links[0]
	if link.URL.String() != "https://example.com/jobs/1" || link.Text != "Read more" || link.Item != (Item{"Developer Delft Read more", "Developer", 1}) {
		t.Errorf("got %+v to %s", link, link.URL)
	}
}

func TestALongItemSaysNothingAboutOneLink(t *testing.T) {
	page := parse(t, `<li><a href="1">Developer</a>`+strings.Repeat("word ", 100)+`</li>`)
	if got := page.Links[0].Item.Text; got != "" {
		t.Errorf("got %q", got)
	}
}

func TestTheSameLinkTwiceCountsOnce(t *testing.T) {
	if page := parse(t, `<a href="1">Developer</a><a href="1">Developer</a><a href="1">Apply</a>`); len(page.Links) != 2 {
		t.Errorf("got %+v", page.Links)
	}
}
