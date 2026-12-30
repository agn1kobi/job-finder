package main

import (
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ParseRegister reads the IND register page and returns every company in its
// table, in page order. The heading row is not a company.
func ParseRegister(page io.Reader) ([]Sponsor, error) {
	doc, err := goquery.NewDocumentFromReader(page)
	if err != nil {
		return nil, err
	}
	var sponsors []Sponsor
	doc.Find("table tr").Each(func(_ int, row *goquery.Selection) {
		number := row.Find("td").Last()
		if number.Length() == 0 {
			return // the heading row has only th cells
		}
		sponsors = append(sponsors, Sponsor{
			Name: strings.TrimSpace(row.Children().First().Text()),
			KvK:  strings.TrimSpace(number.Text()),
		})
	})
	return sponsors, nil
}
