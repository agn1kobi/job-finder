package api

import "net/http"

type letterJSON struct {
	Company      string `json:"company"`
	Role         string `json:"role"`
	Link         string `json:"link"`
	Instructions string `json:"instructions"`
}

func (api *API) letter(r *http.Request) (letterJSON, error) {
	found, err := api.queries.Letter(r.Context(), r.PathValue("id"))
	return letterJSON(found), err
}

type jobText struct {
	Text string `json:"text"`
}

func (api *API) jobText(r *http.Request) (jobText, error) {
	text, err := api.queries.JobText(r.Context(), r.PathValue("id"))
	return jobText{text}, err
}
