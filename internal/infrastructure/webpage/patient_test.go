package webpage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

// busySite refuses the first requests, and counts all of them.
type busySite struct {
	refusals int
	status   int
	wait     string
	asked    int
}

func (s *busySite) answer(w http.ResponseWriter, _ *http.Request) {
	if s.asked++; s.asked <= s.refusals {
		w.Header().Set("Retry-After", s.wait)
		w.WriteHeader(s.status)
	}
}

func TestAskingAgain(t *testing.T) {
	for name, tt := range map[string]struct {
		site  busySite
		want  int
		asked int
	}{
		"too many requests":                   {busySite{refusals: 1, status: http.StatusTooManyRequests}, http.StatusOK, 2},
		"with a time to wait":                 {busySite{refusals: 1, status: http.StatusTooManyRequests, wait: "0"}, http.StatusOK, 2},
		"with a moment to wait for":           {busySite{refusals: 1, status: http.StatusServiceUnavailable, wait: "Fri, 01 Jan 2021 00:00:00 GMT"}, http.StatusOK, 2},
		"gives up":                            {busySite{refusals: 9, status: http.StatusTooManyRequests}, http.StatusTooManyRequests, tries},
		"does not wait for an hour":           {busySite{refusals: 1, status: http.StatusTooManyRequests, wait: "3600"}, http.StatusTooManyRequests, 1},
		"does not ask a broken website again": {busySite{refusals: 1, status: http.StatusServiceUnavailable}, http.StatusServiceUnavailable, 1},
		"accepts a refusal":                   {busySite{refusals: 1, status: http.StatusForbidden}, http.StatusForbidden, 1},
	} {
		t.Run(name, func(t *testing.T) {
			client := &http.Client{Transport: newPatient(fakeweb.Func(tt.site.answer), 1, time.Second, time.Microsecond)}
			response, err := client.Get("https://voorbeeld.recruitee.com")
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if response.StatusCode != tt.want || tt.site.asked != tt.asked {
				t.Errorf("got %d after %d requests, want %d after %d", response.StatusCode, tt.site.asked, tt.want, tt.asked)
			}
		})
	}
}

// busyClient has all turns of two job sites taken, and knows one company with its own address there.
func busyClient() *http.Client {
	busy := newPatient(fakeweb.Func(func(http.ResponseWriter, *http.Request) {}), 1, time.Second, 0)
	busy.turns["recruitee.com"] <- struct{}{}
	busy.turns["homerun.co"] <- struct{}{}
	busy.realName = func(_ context.Context, host string) (string, error) {
		if host == "jobs.voorbeeld.nl" {
			return "proxy.homerun.co.", nil
		}
		return host + ".", nil
	}
	return &http.Client{Transport: busy, Timeout: 20 * time.Millisecond}
}

func TestOnlyABusyJobSiteLetsARequestWait(t *testing.T) {
	for address, wait := range map[string]bool{
		"https://voorbeeld.recruitee.com": true,
		"https://jobs.voorbeeld.nl":       true,
		"https://voorbeeld.nl":            false,
		"https://voorbeeld.ashbyhq.com":   false,
	} {
		t.Run(address, func(t *testing.T) {
			response, err := busyClient().Get(address)
			if err == nil {
				response.Body.Close()
			}
			if waited := err != nil; waited != wait {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestAnAnswerThatNeverEnds(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		http.NewResponseController(w).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	if _, err := Read(NewPatientClient(1, time.Second, 50*time.Millisecond), server.URL); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}
