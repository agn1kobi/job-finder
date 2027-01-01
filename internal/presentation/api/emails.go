package api

import "net/http"

type unclearEmail struct {
	linkedEmail
	Company      string   `json:"company"`
	Role         string   `json:"role"`
	Applications []string `json:"applications"` // the ids of those at that company
}

func (api *API) unclearEmails(r *http.Request) ([]unclearEmail, error) {
	found, err := api.queries.UnclearEmails(r.Context())
	shown := []unclearEmail{}
	for _, email := range found {
		shown = append(shown, unclearEmail{linkedEmail(email.Email), email.Company, email.Role, email.Applications})
	}
	return shown, err
}

func (api *API) ignoreEmail(r *http.Request) (struct{}, error) {
	return struct{}{}, api.commands.IgnoreEmail(r.Context(), r.PathValue("id"))
}

type placeRequest struct {
	Application string `json:"application"`
}

func (api *API) placeEmail(r *http.Request) (applicationJSON, error) {
	request, err := read[placeRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	if err := api.commands.PlaceEmail(r.Context(), r.PathValue("id"), request.Application); err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, request.Application)
}

type addRequest struct {
	Company string `json:"company"`
	Role    string `json:"role"`
}

func (api *API) addFromEmail(r *http.Request) (applicationJSON, error) {
	request, err := read[addRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	id, err := api.commands.AddFromEmail(r.Context(), r.PathValue("id"), request.Company, request.Role)
	if err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, id)
}
