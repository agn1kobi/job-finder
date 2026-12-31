package applog

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestLogKeepsEverythingWhenSaved(t *testing.T) {
	log, err := Read(strings.NewReader("no,company,role,extra\n7,Example,\"Engineer, Java\",keep me\n,Other,,\n"))
	if err != nil {
		t.Fatal(err)
	}
	job := vacancy.Job{Company: "New", KvK: "08013836", Role: "Developer", URL: "https://example.com/1"}
	numbers := log.AddShown([]vacancy.Job{job}, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
	if !slices.Equal(numbers, []int{8}) {
		t.Errorf("numbers = %v, want [8]", numbers)
	}

	path := filepath.Join(t.TempDir(), "data", "log.csv")
	if err := log.Save(path); err != nil {
		t.Fatal(err)
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(again.Rows))
	}
	if first := again.Rows[0]; first["extra"] != "keep me" || first["role"] != "Engineer, Java" {
		t.Errorf("first row changed: %v", first)
	}
	if last := again.Rows[2]; last["no"] != "8" || last["status"] != "to apply" || last["kvk"] != "08013836" || last["first_shown"] != "2026-12-30" {
		t.Errorf("new row = %v", last)
	}
	if !IsSeen(job, again.Entries()) {
		t.Error("a job that was shown must count as seen")
	}
}

func TestOpenWithoutFile(t *testing.T) {
	log, err := Open(filepath.Join(t.TempDir(), "none.csv"))
	if err != nil || len(log.Rows) != 0 {
		t.Errorf("got %v and %v, want an empty log", log, err)
	}
}

// A crash can happen at any moment, so the log must exist at every moment.
func TestLogIsNeverMissingDuringSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.csv")
	log := &Log{Columns: logColumns, Rows: []Row{{"company": "Example"}}}
	if err := log.Save(path); err != nil {
		t.Fatal(err)
	}
	saved := make(chan error, 1)
	go func() {
		for range 500 {
			if err := log.Save(path); err != nil {
				saved <- err
				return
			}
		}
		saved <- nil
	}()
	for {
		select {
		case err := <-saved:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
			if again, err := Open(path); err != nil || len(again.Rows) != 1 {
				t.Fatalf("during a save: got %v and %v, want the one row", again, err)
			}
		}
	}
}

func TestSaveKeepsThePreviousLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.csv")
	for _, company := range []string{"First", "Second"} {
		log := &Log{Columns: logColumns, Rows: []Row{{"company": company}}}
		if err := log.Save(path); err != nil {
			t.Fatal(err)
		}
	}
	for file, want := range map[string]string{path: "Second", path + ".bak": "First"} {
		log, err := Open(file)
		if err != nil || len(log.Rows) != 1 || log.Rows[0]["company"] != want {
			t.Errorf("%s: got %v and %v, want %s", file, log, err, want)
		}
	}
}
