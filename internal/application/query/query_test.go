package query

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestApplicationsSayWhatYouCanDo(t *testing.T) {
	pool := testdb.New(t)
	applications := repository.NewApplications(pool)
	err := applications.Update(context.Background(), func(log *application.Log) error {
		log.Applications = []*application.Application{{Company: "Example", Stage: application.ToApply}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	queries := &Queries{Now: time.Now, Applications: applications, Companies: repository.NewCompanies(pool)}
	items, err := queries.AllApplications(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := items[0].Next; !slices.Equal(got, []application.Stage{application.Applied, application.Skipped}) {
		t.Errorf("got %v", got)
	}
}
