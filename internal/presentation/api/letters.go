package api

import "net/http"

type letterJSON struct {
	Company  string `json:"company"`
	Role     string `json:"role"`
	Link     string `json:"link"`
	Job      string `json:"job"`
	Text     string `json:"text"`
	Question string `json:"question"`
}

func (api *API) letter(r *http.Request) (letterJSON, error) {
	found, err := api.queries.Letter(r.Context(), r.PathValue("id"))
	return letterJSON(found), err
}

type letterRequest struct {
	Job  string `json:"job"`
	Text string `json:"text"`
}

func (api *API) saveLetter(r *http.Request) (letterJSON, error) {
	request, err := read[letterRequest](r)
	if err != nil {
		return letterJSON{}, err
	}
	if err := api.commands.SaveLetter(r.Context(), r.PathValue("id"), request.Job, request.Text); err != nil {
		return letterJSON{}, err
	}
	return api.letter(r)
}

func (api *API) readJob(r *http.Request) (letterJSON, error) {
	if err := api.commands.ReadJob(r.Context(), r.PathValue("id")); err != nil {
		return letterJSON{}, err
	}
	return api.letter(r)
}
