package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const registerURL = "https://ind.nl/en/public-register-recognised-sponsors/public-register-work"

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

// downloadRegister is the register command. It saves the whole register, so
// you can look up a company's KvK number.
func downloadRegister(client *http.Client) error {
	page, err := get(client, registerURL)
	if err != nil {
		return err
	}
	defer page.Close()
	sponsors, err := ParseRegister(page)
	if err != nil {
		return err
	}
	if len(sponsors) == 0 {
		return fmt.Errorf("no companies found: did the register page change?")
	}
	if err := os.MkdirAll(filepath.Dir(registerPath), 0o700); err != nil {
		return err
	}
	file, err := os.Create(registerPath)
	if err != nil {
		return err
	}
	defer file.Close()
	out := csv.NewWriter(file)
	out.Write([]string{"company", "kvk"})
	for _, sponsor := range sponsors {
		out.Write([]string{sponsor.Name, sponsor.KvK})
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return err
	}
	fmt.Printf("%d companies saved to %s\n", len(sponsors), registerPath)
	return nil
}
