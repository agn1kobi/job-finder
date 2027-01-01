package webpage

import (
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	tries      = 3
	firstPause = 2 * time.Second
	longest    = 10 * time.Second
	patience   = 2 * time.Minute // with the waiting for a turn
)

// Many companies share one of these, and they refuse a program that asks too much.
var jobSites = []string{"recruitee.com", "teamtailor.com", "greenhouse.io", "ashbyhq.com", "lever.co", "smartrecruiters.com", "personio.de", "personio.com", "hibob.com", "bamboohr.com", "homerun.co"}

// Homerun blocked a computer that asked too fast, also for the people behind it.
var slowSites = map[string]time.Duration{"homerun.co": time.Second}

type patient struct {
	next  http.RoundTripper
	limit time.Duration // for one answer, until its last byte
	pause time.Duration
	turns map[string]chan struct{}
	// realName gives the name of the server behind an address, because many companies have their
	// own address for a page on a job site.
	realName func(ctx context.Context, host string) (string, error)
}

// NewPatientClient sends each job site only a few requests at once, and asks again later when a
// website says that it gets too many.
func NewPatientClient(atOnce int, connect, limit time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: connect}
	transport := &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: connect, ForceAttemptHTTP2: true, IdleConnTimeout: 10 * time.Second}
	return &http.Client{Timeout: patience, Transport: newPatient(transport, atOnce, limit, firstPause)}
}

func newPatient(next http.RoundTripper, atOnce int, limit, pause time.Duration) patient {
	turns := map[string]chan struct{}{}
	for _, site := range jobSites {
		turns[site] = make(chan struct{}, atOnce)
	}
	for site := range slowSites {
		turns[site] = make(chan struct{}, 1)
	}
	return patient{next, limit, pause, turns, net.DefaultResolver.LookupCNAME}
}

func (p patient) RoundTrip(request *http.Request) (*http.Response, error) {
	site := p.jobSiteOf(request)
	if site == "" {
		return p.ask(request)
	}
	turn := p.turns[site]
	select {
	case turn <- struct{}{}:
		defer time.AfterFunc(slowSites[site], func() { <-turn })
		return p.ask(request)
	case <-request.Context().Done():
		return nil, request.Context().Err()
	}
}

// jobSiteOf is empty for a website that is not on a job site.
func (p patient) jobSiteOf(request *http.Request) string {
	host := request.URL.Hostname()
	if site := lastTwo(host); p.turns[site] != nil {
		return site
	}
	name, err := p.realName(request.Context(), host)
	if site := lastTwo(strings.TrimSuffix(name, ".")); err == nil && p.turns[site] != nil {
		return site
	}
	return ""
}

func lastTwo(host string) string {
	parts := strings.Split(host, ".")
	return strings.Join(parts[max(0, len(parts)-2):], ".")
}

// ask keeps its turn while it waits, so the others do not go on asking a job site that is too busy.
func (p patient) ask(request *http.Request) (*http.Response, error) {
	for try := 1; ; try++ {
		response, err := p.askOnce(request)
		if err != nil || try == tries {
			return response, err
		}
		wait, tooBusy := waitFor(response, p.pause<<(try-1))
		if !tooBusy || wait > longest {
			return response, nil
		}
		response.Body.Close()
		select {
		case <-time.After(wait):
		case <-request.Context().Done():
			return nil, request.Context().Err()
		}
	}
}

func (p patient) askOnce(request *http.Request) (*http.Response, error) {
	ctx, stop := context.WithTimeout(request.Context(), p.limit)
	response, err := p.next.RoundTrip(request.WithContext(ctx))
	if err != nil {
		stop()
		return nil, err
	}
	response.Body = limited{response.Body, stop}
	return response, nil
}

// limited keeps the limit until the whole answer was read.
type limited struct {
	io.ReadCloser
	stop func()
}

func (l limited) Close() error {
	defer l.stop()
	return l.ReadCloser.Close()
}

// A 503 without a time mostly means that the website is broken, so waiting does not help.
func waitFor(response *http.Response, pause time.Duration) (wait time.Duration, tooBusy bool) {
	asked := response.Header.Get("Retry-After")
	if response.StatusCode != http.StatusTooManyRequests && (response.StatusCode != http.StatusServiceUnavailable || asked == "") {
		return 0, false
	}
	if seconds, err := strconv.Atoi(asked); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second, true
	}
	if until, err := http.ParseTime(asked); err == nil {
		return max(0, time.Until(until)), true
	}
	return pause, true
}
