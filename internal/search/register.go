package search

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/agn1kobi/job-finder/internal/vacancy"
	"github.com/agn1kobi/job-finder/internal/webpage"
)

const registerURL = "https://ind.nl/en/public-register-recognised-sponsors/public-register-work"

// ParseRegister reads the IND register page and returns every company in its
// table, in page order. The heading row is not a company.
func ParseRegister(page io.Reader) ([]vacancy.Sponsor, error) {
	doc, err := goquery.NewDocumentFromReader(page)
	if err != nil {
		return nil, err
	}
	var sponsors []vacancy.Sponsor
	doc.Find("table tr").Each(func(_ int, row *goquery.Selection) {
		number := row.Find("td").Last()
		if number.Length() == 0 {
			return // the heading row has only th cells
		}
		sponsors = append(sponsors, vacancy.Sponsor{
			Name: strings.TrimSpace(row.Children().First().Text()),
			KvK:  strings.TrimSpace(number.Text()),
		})
	})
	return sponsors, nil
}

// DownloadRegister is the register command. It stores every company on the
// register, and returns how many there are.
func DownloadRegister(ctx context.Context, client *http.Client, store *Store) (int, error) {
	page, err := webpage.Open(client, registerURL)
	if err != nil {
		return 0, err
	}
	defer page.Close()
	sponsors, err := ParseRegister(page)
	if err != nil {
		return 0, err
	}
	if len(sponsors) == 0 {
		return 0, fmt.Errorf("no companies found: did the register page change?")
	}
	if err := store.SaveRegister(ctx, sponsors); err != nil {
		return 0, err
	}
	fmt.Printf("%d companies on the register\n", len(sponsors))
	return len(sponsors), nil
}
