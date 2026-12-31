package fakeweb

import (
	"net/http"
	"net/http/httptest"
)

type Func func(http.ResponseWriter, *http.Request)

func (answer Func) RoundTrip(r *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	answer(recorder, r)
	response := recorder.Result()
	response.Request = r
	return response, nil
}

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
