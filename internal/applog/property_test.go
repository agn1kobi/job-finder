package applog

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// randomUpdates makes emails about a few applications, on random moments in a
// few weeks. Few days, so that several emails on one day happen often.
func randomUpdates(random *rand.Rand) []mail.Update {
	companies := []string{"Alpha", "Beta"}
	roles := []string{"Backend Developer", "Data Engineer", "Tester"}
	results := []mail.Result{mail.Waiting, mail.Interview, mail.Rejected}
	var updates []mail.Update
	for range 1 + random.IntN(12) {
		sent := time.Date(2026, 11, 10, random.IntN(20*24), 0, 0, 0, time.UTC)
		updates = append(updates, mail.Update{
			Company: companies[random.IntN(len(companies))], Role: roles[random.IntN(len(roles))],
			Result: results[random.IntN(len(results))], Email: mail.Email{Date: sent},
		})
	}
	return updates
}

func copyOf(log *Log) []Application {
	var all []Application
	for _, app := range log.Applications {
		all = append(all, *app)
	}
	return all
}

// Whatever emails there are, two things must always be true. The mail command
// reads the same emails again each time, so the second matters every day.
func TestAnOlderEmailNeverUndoesANewerResult(t *testing.T) {
	for seed := range uint64(2000) {
		random := rand.New(rand.NewPCG(seed, 0)) // the seed gives the same emails each time
		updates := randomUpdates(random)
		log := &Log{}
		log.Apply(updates)

		// 1. An email from an earlier day than the result changes nothing.
		for _, update := range updates {
			row, _ := log.find(update)
			if row == nil || update.Email.Date.Format(time.DateOnly) >= row.ResultDate {
				continue
			}
			before := *row
			log.Apply([]mail.Update{update})
			if *row != before {
				t.Fatalf("seed %d: %s of %s changed\n%+v to\n%+v", seed, update.Result, update.Email.Date, before, *row)
			}
		}

		// 2. Reading all emails again changes nothing.
		before := copyOf(log)
		log.Apply(updates)
		after := copyOf(log)
		if len(after) != len(before) {
			t.Fatalf("seed %d: %d applications became %d", seed, len(before), len(after))
		}
		for i := range before {
			if before[i] != after[i] {
				t.Fatalf("seed %d: reading again changed\n%+v to\n%+v\nemails: %+v", seed, before[i], after[i], updates)
			}
		}
	}
}
