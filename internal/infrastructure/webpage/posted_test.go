package webpage

import (
	"net/url"
	"testing"
	"time"
)

func TestPostedOn(t *testing.T) {
	day := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	for name, tt := range map[string]struct {
		html string
		want time.Time
	}{
		"a day":                 {`<script>{"datePosted": "2026-11-04"}</script>`, day},
		"a moment":              {`<script>{"datePosted":"2026-11-04T23:30:00+01:00"}</script>`, day},
		"a day without zeros":   {`<script>{"datePosted":"2026-11-4"}</script>`, day},
		"the same date twice":   {`<script>{"datePosted":"2026-11-04"},{"datePosted":"2026-11-04"}</script>`, day},
		"no date":               {`<p>Backend Engineer</p>`, time.Time{}},
		"the dates of a list":   {`<script>{"datePosted":"2026-11-04"},{"datePosted":"2026-12-01"}</script>`, time.Time{}},
		"a day that is not one": {`<script>{"datePosted":"2026-13-45"}</script>`, time.Time{}},
	} {
		t.Run(name, func(t *testing.T) {
			page, err := Parse(&url.URL{Scheme: "https", Host: "example.com"}, tt.html)
			if err != nil {
				t.Fatal(err)
			}
			if got := PostedOn(page); !got.Equal(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
