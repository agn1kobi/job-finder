package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const webLog = `no,company,role,status,date_applied,note,result,result_date
1,Alpha,Developer,to apply,,https://example.com/1,,
,Beta,Tester,applied,2026-11-01,,waiting,
,Gamma,PLC Engineer,applied,2026-12-20,,waiting,
,Delta,Developer,applied,2026-12-01,,rejected,2026-12-10
,Closed Company,,exclude,,,,
`

func testWeb(t *testing.T) *Web {
	folder := t.TempDir()
	web := &Web{
		client: http.DefaultClient, logPath: filepath.Join(folder, "log.csv"), flagsPath: filepath.Join(folder, "flags.csv"),
		now: func() time.Time { return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC) },
	}
	if err := os.WriteFile(web.logPath, []byte(webLog), 0o600); err != nil {
		t.Fatal(err)
	}
	return web
}

// send calls the page like a browser does. A nil form means: open the page.
func send(web *Web, path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
	method := http.MethodPost
	if form == nil {
		method = http.MethodGet
	}
	request := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	answer := httptest.NewRecorder()
	web.Handler().ServeHTTP(answer, request)
	return answer
}

func rowForm(index, company, role string, more ...string) url.Values {
	form := url.Values{"index": {index}, "company": {company}, "role": {role}}
	for i := 0; i < len(more); i += 2 {
		form.Set(more[i], more[i+1])
	}
	return form
}

func rowAt(t *testing.T, web *Web, index int) Row {
	t.Helper()
	log, err := OpenLog(web.logPath)
	if err != nil {
		t.Fatal(err)
	}
	return log.Rows[index]
}

func TestPageFiltersAndSorts(t *testing.T) {
	tests := []struct {
		name, path string
		want       []string // companies, in this order
	}{
		{"newest application first, no date last", "/", []string{"Gamma", "Delta", "Beta", "Alpha", "Closed Company"}},
		{"by company", "/?sort=company", []string{"Alpha", "Beta", "Closed Company", "Delta", "Gamma"}},
		{"longest wait first", "/?sort=-days&show=waiting", []string{"Beta", "Gamma"}},
		{"no answer for a long time", "/?show=no+answer+in+30+days", []string{"Beta"}},
		{"closed", "/?show=closed", []string{"Delta"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := send(testWeb(t), tt.path, nil).Body.String()
			var got []string
			for _, line := range strings.Split(page, "\n") {
				if name, found := strings.CutPrefix(strings.TrimSpace(line), `<td class="company">`); found {
					got = append(got, strings.TrimSuffix(name, "</td>"))
				}
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
	if page := send(testWeb(t), "/", nil).Body.String(); !strings.Contains(page, `<a href="https://example.com/1"`) {
		t.Error("the job has no link")
	}
}

func TestMarkFromThePage(t *testing.T) {
	web := testWeb(t)
	answer := send(web, "/mark", rowForm("0", "Alpha", "Developer", "action", "Applied", "back", "/?show=to+apply"))
	if answer.Code != http.StatusSeeOther || answer.Header().Get("Location") != "/?show=to+apply" {
		t.Errorf("got %d to %q", answer.Code, answer.Header().Get("Location"))
	}
	if row := rowAt(t, web, 0); row["status"] != "applied" || row["date_applied"] != "2026-12-30" || row["result"] != "waiting" {
		t.Errorf("Alpha = %v", row)
	}

	send(web, "/mark", rowForm("1", "Beta", "Tester", "action", "Rejected"))
	row := rowAt(t, web, 1)
	if row["result"] != "rejected" || row["result_date"] != "2026-12-30" || row["date_applied"] != "2026-11-01" {
		t.Errorf("Beta = %v", row)
	}
	if isNews(row, Interview, "2026-12-29") {
		t.Error("an older email must not undo a click")
	}
	if !isNews(row, Interview, "2027-01-05") {
		t.Error("a late invitation must still count")
	}
}

func TestMarkRefuses(t *testing.T) {
	tests := []struct {
		name string
		form url.Values
	}{
		{"another row than the page showed", rowForm("1", "Alpha", "Developer", "action", "Rejected")},
		{"a row that does not exist", rowForm("99", "Alpha", "Developer", "action", "Applied")},
		{"an action that does not fit", rowForm("4", "Closed Company", "", "action", "Applied")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			web := testWeb(t)
			send(web, "/mark", tt.form)
			if content, _ := os.ReadFile(web.logPath); string(content) != webLog {
				t.Errorf("the log changed:\n%s", content)
			}
			if page := send(web, "/", nil).Body.String(); !strings.Contains(page, "Not done:") {
				t.Error("the page does not say that it failed")
			}
		})
	}
}

func TestOtherWebsitesAreRefused(t *testing.T) {
	web := testWeb(t)
	form := rowForm("0", "Alpha", "Developer", "action", "Applied")
	if got := send(web, "/mark", form, "Sec-Fetch-Site", "cross-site").Code; got != http.StatusForbidden {
		t.Errorf("a form on another website: got %d", got)
	}
	request := httptest.NewRequest(http.MethodGet, "http://evil.example:8080/", nil)
	answer := httptest.NewRecorder()
	web.Handler().ServeHTTP(answer, request)
	if answer.Code != http.StatusForbidden {
		t.Errorf("another name for this computer: got %d", answer.Code)
	}
}

func TestFlag(t *testing.T) {
	web := testWeb(t)
	send(web, "/flag", rowForm("3", "Delta", "Developer", "note", "this was a confirmation"))
	send(web, "/flag", rowForm("1", "Beta", "Tester", "note", "wrong, twice"))
	want := `flagged_on,company,role,status,result,problem
2026-12-30,Delta,Developer,applied,rejected,this was a confirmation
2026-12-30,Beta,Tester,applied,waiting,"wrong, twice"
`
	if got, _ := os.ReadFile(web.flagsPath); string(got) != want {
		t.Errorf("got\n%s", got)
	}
}

func TestFindAddsNewJobsOnce(t *testing.T) {
	board := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "absolute_url": "https://example.com/2",
			"location": {"name": "Utrecht"}, "first_published": "2026-12-05T03:57:35Z"}]}`))
	}))
	defer board.Close()
	boardKinds["test"] = boardKind{board.URL + "/%s", ParseGreenhouse}
	defer delete(boardKinds, "test")

	web := testWeb(t)
	web.boards = []Board{{Sponsor{"New Company", "1"}, "test", "new"}}
	send(web, "/find", url.Values{})
	send(web, "/find", url.Values{})
	log, err := OpenLog(web.logPath)
	if err != nil || len(log.Rows) != 6 {
		t.Fatalf("got %d rows and %v, want 6", len(log.Rows), err)
	}
	if row := log.Rows[5]; row["company"] != "New Company" || GroupOf(row) != ToApply {
		t.Errorf("new row = %v", row)
	}
}

func TestPageWarnsWhenTheWebsiteIsAGuess(t *testing.T) {
	web := testWeb(t)
	web.foundPath = filepath.Join(t.TempDir(), "companies.csv")
	log := "company,role,kvk,status\nAlpha,Developer,11111111,to apply\nBeta,Developer,22222222,to apply\n"
	if err := os.WriteFile(web.logPath, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	err := saveFound(web.foundPath, []Found{
		{Board{Sponsor{"Alpha", "11111111"}, "page", "x"}, "https://alpha.example", "name", ""},
		{Board{Sponsor{"Beta", "22222222"}, "page", "x"}, "https://beta.example", "kvk", ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	page := send(web, "/", nil).Body.String()
	if !strings.Contains(page, "https://alpha.example") || strings.Contains(page, "https://beta.example") {
		t.Error("only Alpha needs a check: Beta shows its KvK number")
	}
}
