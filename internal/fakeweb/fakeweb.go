// Package fakeweb answers web requests in tests, so no test needs the internet.
package fakeweb

import (
	"net/http"
	"net/http/httptest"
)

// Func answers every request of a client, whatever the address. Use it as the
// Transport of an http.Client.
type Func func(http.ResponseWriter, *http.Request)

func (answer Func) RoundTrip(r *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	answer(recorder, r)
	response := recorder.Result()
	response.Request = r
	return response, nil
}

// Sites is a small web: a map of address, without https://, to page.
type Sites map[string]string

func (sites Sites) RoundTrip(r *http.Request) (*http.Response, error) {
	return Func(func(w http.ResponseWriter, r *http.Request) {
		page, found := sites[r.URL.Host+r.URL.Path]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(page))
	}).RoundTrip(r)
}
