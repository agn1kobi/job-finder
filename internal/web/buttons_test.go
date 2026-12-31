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
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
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

func webWithCollector(t *testing.T, collector *fakeCollector) *Server {
	t.Helper()
	web := testWeb(t)
	web.collector = collector
	return web
}

func click(web *Server, button string) *httptest.ResponseRecorder {
	return send(web, button, url.Values{})
}

func messageAfter(web *Server, button string) string {
	click(web, button)
	_, message, _ := strings.Cut(send(web, "/", nil).Body.String(), `<p class="message" role="status">`)
	message, _, _ = strings.Cut(message, "</p>")
	return message
}

func storeJob(t *testing.T, web *Server) {
	t.Helper()
	job := vacancy.Job{Company: "New Company", KvK: "1", Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}
	if err := web.jobs.Save(context.Background(), []board.Result{{Jobs: []vacancy.Job{job}}}); err != nil {
		t.Fatal(err)
	}
}

func jobsWereFetched(t *testing.T, web *Server, ago time.Duration) {
	t.Helper()
	err := web.health.Record(context.Background(), health.Fetch, func() (health.Result, error) { return health.Result{Found: 1}, nil })
	if err != nil {
		t.Fatal(err)
	}
	web.now = func() time.Time { return time.Now().Add(ago) }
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
	web := webWithCollector(t, &fakeCollector{})
	web.working.Lock()
	if page := click(web, "/email").Body.String(); !strings.Contains(page, errBusy.Error()) {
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
			web := webWithCollector(t, &fakeCollector{})
			web.working.Lock()
			if got := messageAfter(web, button); got != "Not done: "+errBusy.Error() {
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

func TestFindAddsAJobOnlyOnce(t *testing.T) {
	web := webWithCollector(t, &fakeCollector{})
	storeJob(t, web)
	click(web, "/find")
	before := len(load(t, web).Applications)
	click(web, "/find")
	if after := len(load(t, web).Applications); after != before {
		t.Errorf("%d applications became %d", before, after)
	}
}

func TestFindDownloadsJobsOnlyWhenTheyAreOld(t *testing.T) {
	for name, tt := range map[string]struct {
		age  time.Duration
		want int
	}{"fresh": {time.Hour, 0}, "old": {jobsStayFresh + time.Hour, 1}} {
		t.Run(name, func(t *testing.T) {
			collector := &fakeCollector{}
			web := webWithCollector(t, collector)
			jobsWereFetched(t, web, tt.age)
			click(web, "/find")
			if collector.fetches != tt.want {
				t.Errorf("downloaded %d times, want %d", collector.fetches, tt.want)
			}
		})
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
