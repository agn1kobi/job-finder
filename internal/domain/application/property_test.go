package application

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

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

const randomLogs = 2000

func randomLog(seed uint64) (*Log, []mail.Update) {
	updates := randomUpdates(rand.New(rand.NewPCG(seed, 0)))
	log := &Log{}
	log.Apply(updates)
	return log, updates
}

func olderThanTheResult(log *Log, updates []mail.Update) (older []mail.Update) {
	for _, update := range updates {
		row, _ := log.ApplicationOf(update)
		if row != nil && exactly(update.Email.Date) < row.StageAt {
			older = append(older, update)
		}
	}
	return older
}

func TestAnOlderEmailNeverUndoesANewerResult(t *testing.T) {
	for seed := range uint64(randomLogs) {
		log, updates := randomLog(seed)
		before := copyOf(log)
		log.Apply(olderThanTheResult(log, updates))
		if after := copyOf(log); !slices.Equal(before, after) {
			t.Fatalf("seed %d: older emails changed\n%+v to\n%+v", seed, before, after)
		}
	}
}

func TestReadingTheSameEmailsAgainChangesNothing(t *testing.T) {
	for seed := range uint64(randomLogs) {
		log, updates := randomLog(seed)
		before := copyOf(log)
		log.Apply(updates)
		if after := copyOf(log); !slices.Equal(before, after) {
			t.Fatalf("seed %d: reading again changed\n%+v to\n%+v", seed, before, after)
		}
	}
}
