// Package failure says what kind of error a command or query gave, so that who asked does not
// need to know the errors of the domain.
package failure

import (
	"errors"

	"github.com/agn1kobi/job-finder/internal/application/command"
	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/letter"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/domain/work"
)

func IsNotFound(err error) bool {
	return errors.Is(err, application.ErrNotFound) || errors.Is(err, company.ErrNotFound) || errors.Is(err, work.ErrNotFound)
}

// IsRefused is for what the rules do not allow, or not now.
func IsRefused(err error) bool {
	var stage *application.StageError
	return errors.As(err, &stage) || errors.Is(err, application.ErrNothingToChange) || errors.Is(err, application.ErrNoCompany) ||
		errors.Is(err, application.ErrSameApplication) || errors.Is(err, letter.ErrNoLink) || errors.Is(err, letter.ErrUnreadable) ||
		errors.Is(err, company.ErrCannotJoin) || errors.Is(err, vacancy.ErrUnknownType) || errors.Is(err, company.ErrBadWebsite) || errors.Is(err, company.ErrUnreadableWebsite) || errors.Is(err, command.ErrBusy) || errors.Is(err, work.ErrTooEarly)
}
