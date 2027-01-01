package api

import "net/http"

type registerResult struct {
	Companies int `json:"companies"`
}

func (api *API) downloadRegister(r *http.Request) (registerResult, error) {
	count, err := api.commands.DownloadRegister(r.Context())
	return registerResult{count}, err
}
