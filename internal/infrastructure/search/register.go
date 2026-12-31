package search

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

const registerURL = "https://ind.nl/en/public-register-recognised-sponsors/public-register-work"

func ParseRegister(page io.Reader) ([]vacancy.Sponsor, error) {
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

func DownloadRegister(ctx context.Context, client *http.Client, store *repository.Companies) (int, error) {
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
