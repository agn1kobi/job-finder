package api

import (
	"net/http"
	"strconv"
)

type work struct {
	Kind    string `json:"kind"`
	Running bool   `json:"running"`
	Waiting bool   `json:"waiting"`
	Done    int    `json:"done"`
	Total   int    `json:"total"`
	Found   int    `json:"found"`
	Problem string `json:"problem"`
	Silent  bool   `json:"silent"`
}

func (api *API) work(r *http.Request) ([]work, error) {
	tasks, err := api.queries.Work(r.Context())
	shown := []work{}
	for _, task := range tasks {
		shown = append(shown, work(task))
	}
	return shown, err
}

// start answers right away, and the work goes on after that.
func (api *API) start(kind string) func(*http.Request) ([]work, error) {
	return func(r *http.Request) ([]work, error) {
		if err := api.commands.StartWork(r.Context(), kind); err != nil {
			return nil, err
		}
		return api.work(r)
	}
}

// findJobs looks for one type of role with ?type=data, and for all of them without it.
func (api *API) findJobs(r *http.Request) ([]work, error) {
	if err := api.commands.StartFindingJobs(r.Context(), r.URL.Query().Get("type")); err != nil {
		return nil, err
	}
	return api.work(r)
}

// doPart is for the queue, which asks again after every answer that is not 200.
func (api *API) doPart(r *http.Request) (struct{}, error) {
	part, err := strconv.Atoi(r.PathValue("part"))
	if err != nil {
		return struct{}{}, errUnreadable
	}
	return struct{}{}, api.commands.DoPart(r.Context(), r.PathValue("id"), part)
}
