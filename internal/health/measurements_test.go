package health

import (
	"context"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestMeasurementsShowsTheNewestAndTheOneBefore(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	_, err := pool.Exec(ctx, `INSERT INTO measurements (name, percent, commit) VALUES
		('coverage', 60, 'a'), ('applog', 80, 'a'), ('coverage', 70, 'b'), ('coverage', 75.5, 'c')`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewStore(pool).Measurements(ctx, time.Now())
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v and %v, want one of each kind", got, err)
	}
	if first := got[0]; first.Name != "applog" || first.Before != 0 {
		t.Errorf("first = %+v, want applog with nothing before", first)
	}
	if second := got[1]; second.Percent != 75.5 || second.Before != 70 || second.Commit != "c" || second.Age != "just updated" {
		t.Errorf("second = %+v, want 75.5 and 70 before", second)
	}
}
