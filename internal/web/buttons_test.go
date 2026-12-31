package web

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/app"
	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

type fakeCollector struct {
	err     error
	emails  int
	fetches int
	jobs    func()
}

func (c *fakeCollector) Email(_ context.Context, progress inbox.Progress) (int, error) {
	progress(c.emails, 2*c.emails)
	return c.emails, c.err
}

func (c *fakeCollector) Jobs(context.Context) (health.Result, error) {
	c.fetches++
	if c.jobs != nil {
		c.jobs()
	}
	return health.Result{}, c.err
}

func (c *fakeCollector) Backup(_ context.Context, w io.Writer) error {
	if c.err != nil {
		return c.err
	}
	_, err := io.WriteString(w, "all rows")
	return err
}

func click(web *testSite, button string) *httptest.ResponseRecorder {
	return send(web, button, url.Values{})
}

func messageAfter(web *testSite, button string) string {
	click(web, button)
	_, message, _ := strings.Cut(send(web, "/", nil).Body.String(), `<p class="message" role="status">`)
	message, _, _ = strings.Cut(message, "</p>")
	return message
}

func storeJob(t *testing.T, web *testSite) {
	t.Helper()
	company := testdb.AddCompany(t, web.pool, board.Board{Sponsor: vacancy.Sponsor{Name: "New Company", KvK: "1"}})
	job := vacancy.Job{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}
	if err := web.jobs.Save(context.Background(), []board.Result{{Board: company, Jobs: []vacancy.Job{job}}}); err != nil {
		t.Fatal(err)
	}
}

func TestCheckEmailSays(t *testing.T) {
	for name, tt := range map[string]struct {
		collector fakeCollector
		want      string
	}{
		"how far it is":        {fakeCollector{emails: 3}, "3 of 6 new emails stored"},
		"how many are new":     {fakeCollector{emails: 3}, "Done: 3 new emails."},
		"that there are more":  {fakeCollector{emails: 3, err: context.DeadlineExceeded}, "<button>Go on</button>"},
		"what went wrong":      {fakeCollector{err: errors.New("no internet")}, "Not done: no internet"},
		"that nothing arrived": {fakeCollector{err: context.DeadlineExceeded}, "Not done: "},
	} {
		t.Run(name, func(t *testing.T) {
			if page := click(webWithCollector(t, &tt.collector), "/email").Body.String(); !strings.Contains(page, tt.want) {
				t.Errorf("the page does not say %q:\n%s", tt.want, page)
			}
		})
	}
}

func TestCheckEmailRefusesASecondClickMeanwhile(t *testing.T) {
	web := webWithCollector(t, &fakeCollector{err: app.ErrBusy})
	if page := click(web, "/email").Body.String(); !strings.Contains(page, app.ErrBusy.Error()) {
		t.Errorf("got %s", page)
	}
}

func TestAButtonSaysWhatWentWrong(t *testing.T) {
	for _, button := range []string{"/find", "/backup"} {
		t.Run(button, func(t *testing.T) {
			web := webWithCollector(t, &fakeCollector{err: errors.New("no internet")})
			if got := messageAfter(web, button); got != "Not done: no internet" {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestAButtonRefusesASecondClickMeanwhile(t *testing.T) {
	for _, button := range []string{"/find", "/backup"} {
		t.Run(button, func(t *testing.T) {
			web := webWithCollector(t, &fakeCollector{err: app.ErrBusy})
			if got := messageAfter(web, button); got != "Not done: "+app.ErrBusy.Error() {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestFindAddsANewJob(t *testing.T) {
	collector := &fakeCollector{}
	web := webWithCollector(t, collector)
	collector.jobs = func() { storeJob(t, web) }
	click(web, "/find")
	apps := load(t, web).Applications
	if last := apps[len(apps)-1]; last.Company != "New Company" || applog.GroupOf(last) != applog.ToApply {
		t.Errorf("the last application is %+v", last)
	}
}

func TestBackupIsAFileToSave(t *testing.T) {
	answer := click(webWithCollector(t, &fakeCollector{}), "/backup")
	if got := answer.Header().Get("Content-Disposition"); got != `attachment; filename="job-finder-2026-12-30.dump"` {
		t.Errorf("got %q", got)
	}
}

func TestBackupHasTheData(t *testing.T) {
	if got := click(webWithCollector(t, &fakeCollector{}), "/backup").Body.String(); got != "all rows" {
		t.Errorf("got %q", got)
	}
}

func TestOnlyAClickStartsWork(t *testing.T) {
	for _, button := range []string{"/email", "/find", "/backup"} {
		t.Run(button, func(t *testing.T) {
			if got := send(testWeb(t), button, nil).Code; got != http.StatusMethodNotAllowed {
				t.Errorf("a link to it got %d, want 405", got)
			}
		})
	}
}
