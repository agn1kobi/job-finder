// Package applog keeps the application log: the jobs you saw and applied to,
// and what came of them.
package applog

import (
	"encoding/csv"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

var logColumns = []string{"no", "company", "role", "kvk", "first_shown", "status",
	"date_applied", "note", "result", "result_date"}

// Row is one line of the log, by column name.
type Row map[string]string

// Entry is one row of the application log.
type Entry struct {
	Company string
	Role    string
	Status  string
}

// Log is the whole application log. Working by column name means that
// extra columns in the file survive when we save it.
type Log struct {
	Columns []string
	Rows    []Row
}

// Read reads a log with a heading row.
func Read(file io.Reader) (*Log, error) {
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return &Log{Columns: slices.Clone(logColumns)}, nil
	}
	log := &Log{Columns: lines[0]}
	for _, line := range lines[1:] {
		row := Row{}
		for i, value := range line {
			row[log.Columns[i]] = value
		}
		log.Rows = append(log.Rows, row)
	}
	for _, column := range logColumns {
		if !slices.Contains(log.Columns, column) {
			log.Columns = append(log.Columns, column)
		}
	}
	return log, nil
}

// Open reads the log from disk. A missing file is an empty log.
func Open(path string) (*Log, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Log{Columns: slices.Clone(logColumns)}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return Read(file)
}

// Save writes the log. It writes a new file first and then swaps it in,
// so a crash halfway never leaves a broken or missing log. The previous one is
// copied to .bak.
func (log *Log) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path+".new", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	out := csv.NewWriter(file)
	out.Write(log.Columns)
	for _, row := range log.Rows {
		line := make([]string, len(log.Columns))
		for i, column := range log.Columns {
			line[i] = row[column]
		}
		out.Write(line)
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	// Copy, not rename: after a rename there would be no log for a moment, and
	// a missing log counts as an empty one.
	if err := copyFile(path, path+".bak"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Rename(path+".new", path)
}

func copyFile(from, to string) error {
	content, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, content, 0o600)
}

// Entries returns the part of each row that IsSeen needs.
func (log *Log) Entries() []Entry {
	var entries []Entry
	for _, row := range log.Rows {
		entries = append(entries, Entry{Company: row["company"], Role: row["role"], Status: row["status"]})
	}
	return entries
}

// AddShown adds jobs as "to apply" and returns the number each one got.
// Numbers continue after the highest one in the log.
func (log *Log) AddShown(jobs []vacancy.Job, today time.Time) []int {
	highest := 0
	for _, row := range log.Rows {
		if n, err := strconv.Atoi(row["no"]); err == nil {
			highest = max(highest, n)
		}
	}
	var numbers []int
	for _, job := range jobs {
		highest++
		numbers = append(numbers, highest)
		log.Rows = append(log.Rows, Row{
			"no": strconv.Itoa(highest), "company": job.Company, "role": job.Role, "kvk": job.KvK,
			"first_shown": today.Format(time.DateOnly), "status": "to apply", "note": job.URL,
		})
	}
	return numbers
}

// ParseEntries reads application-log.csv and returns its rows without the heading.
func ParseEntries(file io.Reader) ([]Entry, error) {
	log, err := Read(file)
	if err != nil {
		return nil, err
	}
	return log.Entries(), nil
}

// IsSeen is true when the job must not be shown again: the same company and
// role are in the log, or the company has a row with status "exclude" or
// "already applied".
func IsSeen(job vacancy.Job, log []Entry) bool {
	return slices.ContainsFunc(log, func(entry Entry) bool {
		if !vacancy.SameCompany(job.Company, entry.Company) {
			return false
		}
		return entry.Status == "exclude" || entry.Status == "already applied" ||
			vacancy.SameRole(job.Role, entry.Role)
	})
}
