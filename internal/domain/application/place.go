package application

import (
	"errors"
	"slices"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

var ErrNoCompany = errors.New("fill in the company")

func (log *Log) chosen(update mail.Update) *Application {
	if update.ChosenID == "" {
		return nil
	}
	row, err := log.Find(update.ChosenID)
	if err != nil {
		return nil
	}
	return log.originalOf(row)
}

// Place puts an email at the application that you chose. What the email says then counts at once.
func (log *Log) Place(update mail.Update, id string) (*Application, error) {
	row, err := log.Find(id)
	if err != nil {
		return nil, err
	}
	row = log.originalOf(row)
	row.apply(update)
	return row, nil
}

func (log *Log) AddFrom(update mail.Update, company, role string) (*Application, error) {
	update.Company, update.Role = strings.TrimSpace(company), strings.TrimSpace(role)
	if update.Company == "" {
		return nil, ErrNoCompany
	}
	row := log.add(update)
	row.apply(update)
	return row, nil
}

func (log *Log) AtCompany(name string) []*Application {
	rows, _ := log.rolesAt(vacancy.NameOf(name))
	return slices.DeleteFunc(rows, func(row *Application) bool { return row.ID == "" || row.IsDuplicate() })
}
