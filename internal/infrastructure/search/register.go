package search

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

const registerURL = "https://ind.nl/en/public-register-recognised-sponsors/public-register-work"

func parseRegister(page io.Reader) ([]vacancy.Sponsor, error) {
	doc, err := goquery.NewDocumentFromReader(page)
	if err != nil {
		return nil, err
	}
	var sponsors []vacancy.Sponsor
	doc.Find("table tr").Each(func(_ int, row *goquery.Selection) {
		number := row.Find("td").Last()
		if number.Length() == 0 {
			return
		}
		sponsors = append(sponsors, vacancy.Sponsor{
			Name: strings.TrimSpace(row.Children().First().Text()),
			KvK:  strings.TrimSpace(number.Text()),
		})
	})
	return sponsors, nil
}

type Register struct{ Internet *http.Client }

func (r Register) Sponsors() ([]vacancy.Sponsor, error) {
	page, err := webpage.Open(r.Internet, registerURL)
	if err != nil {
		return nil, err
	}
	defer page.Close()
	sponsors, err := parseRegister(page)
	if err == nil && len(sponsors) == 0 {
		err = errors.New("no companies found: did the register page change?")
	}
	return sponsors, err
}
