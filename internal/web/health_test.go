package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestHealthPage(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), health.NewStore(pool))
	web.now = time.Now
	if page := send(web, "/health", nil); page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Nothing measured yet") {
		t.Errorf("without data: got %d", page.Code)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO measurements (name, percent, commit) VALUES ('coverage', 70, 'a'), ('coverage', 81.4, 'b')"); err != nil {
		t.Fatal(err)
	}
	broken := errors.New("<b>down</b>")
	if err := web.health.Record(ctx, health.Fetch, func() (health.Result, error) { return health.Result{Found: 1234, Failed: 56}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := web.health.Record(ctx, health.Sync, func() (health.Result, error) { return health.Result{}, broken }); !errors.Is(err, broken) {
		t.Fatal(err)
	}
	page := send(web, "/health", nil).Body.String()
	for _, want := range []string{
		`<td>Jobs: just updated</td><td class="number">1234</td><td class="number">56</td>`,
		`<td class="late">Email: never. The last try failed: &lt;b&gt;down&lt;/b&gt;`, // an error can hold text from a website
		`<td class="number">81%</td><td class="number">70%</td><td>just updated, version b</td>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not have %s\n%s", want, page)
		}
	}
}
