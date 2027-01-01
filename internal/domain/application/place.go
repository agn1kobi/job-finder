package application

import (
	"errors"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

var (
	ErrNoCompany       = errors.New("fill in the company")
	ErrNothingToChange = errors.New("this email changes nothing anymore")
)

// Place puts an email at the application that you chose. What the email says then counts at once.
func (log *Log) Place(update mail.Update, id string) (*Application, error) {
	row, err := log.Find(id)
	if err != nil {
		return nil, err
	}
	row = log.originalOf(row)
	log.takeBack(update, row)
	row.apply(update)
	return row, nil
}

func (log *Log) AddFrom(update mail.Update, company, role string) (*Application, error) {
	update.Company, update.Role = strings.TrimSpace(company), strings.TrimSpace(role)
	if update.Company == "" {
		return nil, ErrNoCompany
	}
	row := log.add(update)
	log.takeBack(update, row)
	row.apply(update)
	return row, nil
}

// takeBack is for an email that was at the wrong application. Your own click there stays.
func (log *Log) takeBack(update mail.Update, to *Application) {
	wrong, err := log.Find(update.EarlierID)
	if err != nil {
		return
	}
	wrong = log.originalOf(wrong)
	if wrong != to && wrong.Stage == stageOf(update.Result) && wrong.StageAt == exactly(update.Email.Date) {
		wrong.Stage, wrong.StageAt = Applied, wrong.AppliedAt
	}
}
