package jobsite

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestFeeds(t *testing.T) {
	sponsor := vacancy.Sponsor{Name: "Example B.V.", KvK: "08013836"}
	tests := []struct {
		name  string
		parse func(io.Reader, vacancy.Sponsor) ([]vacancy.Job, error)
		body  string
		link  string
		place string
	}{
		{"SmartRecruiters", ParseSmartRecruiters, `{"content": [{"id": "7", "name": "Backend Engineer", "releasedDate": "2026-12-08T13:38:17.639Z",
			"location": {"fullLocation": "Delft, ZH, Netherlands"}, "company": {"identifier": "Example"}}]}`,
			"https://jobs.smartrecruiters.com/Example/7", "Delft, ZH, Netherlands"},
		{"Personio", ParsePersonio, `<workzag-jobs><position><office>Berlin</office><additionalOffices><office>Delft</office></additionalOffices>
			<name>Backend Engineer</name><createdAt>2026-12-08T10:48:46+00:00</createdAt><applyUrl>https://example.com/7</applyUrl></position></workzag-jobs>`,
			"https://example.com/7", "Berlin; Delft"},
		{"Teamtailor", ParseTeamtailor, `<rss xmlns:tt="https://teamtailor.com/locations"><channel><item><title>Backend Engineer</title>
			<pubDate>Tue, 08 Dec 2026 09:13:51 +0100</pubDate><link>https://example.com/7</link>
			<tt:locations><tt:location><tt:city>Delft</tt:city><tt:country>Netherlands</tt:country></tt:location></tt:locations></item></channel></rss>`,
			"https://example.com/7", "Delft, Netherlands"},
		{"HiBob", ParseHiBob, `{"jobAdDetails": [{"id": "7", "title": "Backend Engineer", "site": "Delft", "country": "Netherlands", "publishedAt": "2026-12-08T11:05:47.06Z"}]}`,
			"/jobs/7", "Delft, Netherlands"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := vacancy.Job{Company: "Example B.V.", KvK: "08013836", Role: "Backend Engineer", URL: tt.link, Location: tt.place, PostedOn: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)}
			got, err := tt.parse(strings.NewReader(tt.body), sponsor)
			if err != nil || len(got) != 1 || got[0] != want {
				t.Errorf("\n got %v and %v\nwant %v", got, err, want)
			}
		})
	}
}
