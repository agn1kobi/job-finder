package application

import "errors"

var ErrSameApplication = errors.New("these two are already the same application")

func (row *Application) IsDuplicate() bool { return row.OriginalID != "" }

// MarkDuplicate gives the original. That is never a duplicate itself, so nobody has to follow a chain.
func (log *Log) MarkDuplicate(id, originalID string) (*Application, error) {
	row, err := log.Find(id)
	if err != nil {
		return nil, err
	}
	chosen, err := log.Find(originalID)
	if err != nil {
		return nil, err
	}
	original := log.originalOf(chosen)
	if original == row {
		return nil, ErrSameApplication
	}
	for _, duplicate := range log.DuplicatesOf(row.ID) {
		duplicate.OriginalID = original.ID
	}
	row.OriginalID = original.ID
	return original, nil
}

func (log *Log) UnmarkDuplicate(id string) error {
	row, err := log.Find(id)
	if err != nil {
		return err
	}
	row.OriginalID = ""
	return nil
}

func (log *Log) DuplicatesOf(id string) (duplicates []*Application) {
	for _, row := range log.Applications {
		if row.IsDuplicate() && row.OriginalID == id {
			duplicates = append(duplicates, row)
		}
	}
	return duplicates
}

// originalOf gives the row itself when it is no duplicate.
func (log *Log) originalOf(row *Application) *Application {
	if !row.IsDuplicate() {
		return row
	}
	original, err := log.Find(row.OriginalID)
	if err != nil {
		return row
	}
	return original
}
