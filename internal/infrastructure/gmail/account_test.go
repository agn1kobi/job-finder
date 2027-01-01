package gmail

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func askedFor(t *testing.T) url.Values {
	t.Helper()
	var asked url.Values
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Query()
		fmt.Fprint(w, `{}`)
	})}
	account := Account{Address: "https://gmail.example", Connect: func(context.Context) (*http.Client, error) { return client, nil }}
	none := func(context.Context, []string) ([]string, error) { return nil, nil }
	if err := account.Download(context.Background(), none, func([]mail.Message, int) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return asked
}

func TestDownloadAlsoLooksInTheTrash(t *testing.T) {
	if got := askedFor(t).Get("includeSpamTrash"); got != "true" {
		t.Errorf("got %q", got)
	}
}

func TestDownloadLeavesOutSpam(t *testing.T) {
	if got := askedFor(t).Get("q"); !strings.Contains(got, "-in:spam") {
		t.Errorf("got %q", got)
	}
}
