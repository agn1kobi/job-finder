package jobsite

import (
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func TestTheTextOfAJob(t *testing.T) {
	job := strings.TrimSpace(strings.Repeat("You test things. ", 30))
	pages := Pages{&http.Client{Transport: fakeweb.Sites{"example.com/1": "<p>" + job + "</p>", "example.com/2": "Loading"}}}
	for path, want := range map[string]string{"1": job, "2": "", "gone": ""} {
		t.Run(path, func(t *testing.T) {
			if got, err := pages.JobText("https://example.com/" + path); got != want || (err == nil) != (want != "") {
				t.Errorf("got %q and %v", got, err)
			}
		})
	}
}
