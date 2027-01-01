package jobsite

import (
	"errors"
	"net/http"

	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

type Pages struct{ Internet *http.Client }

func (p Pages) JobText(address string) (string, error) {
	page, err := webpage.Read(p.Internet, address)
	if err != nil {
		return "", err
	}
	text, err := webpage.JobText(page)
	if err == nil && text == "" {
		return "", errors.New("it shows no text")
	}
	return text, err
}
