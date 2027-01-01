package api

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/application/command"
)

type foundJobs struct {
	Added int `json:"added"`
}

// findJobs looks for one type of role with ?type=data, and for jobs without a date with ?undated=true.
func (api *API) findJobs(r *http.Request) (foundJobs, error) {
	values := r.URL.Query()
	ids, err := api.commands.FindJobs(r.Context(), command.Search{RoleType: values.Get("type"), Undated: values.Get("undated") == "true"})
	return foundJobs{len(ids)}, err
}

func (api *API) backup(w http.ResponseWriter, r *http.Request) {
	var file bytes.Buffer
	if err := api.commands.Backup(r.Context(), &file); err != nil {
		sendProblem(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="job-finder-%s.dump"`, api.commands.Now().Format(time.DateOnly)))
	w.Write(file.Bytes())
}
