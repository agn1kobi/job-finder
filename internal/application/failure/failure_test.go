package failure

import (
	"errors"
	"fmt"
	"testing"

	"github.com/agn1kobi/job-finder/internal/application/command"
	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
)

func TestKindOfFailure(t *testing.T) {
	for name, tt := range map[string]struct {
		err               error
		notFound, refused bool
	}{
		"no application":    {application.ErrNotFound, true, false},
		"no company":        {company.ErrNotFound, true, false},
		"wrong stage":       {&application.StageError{}, false, true},
		"nothing to change": {application.ErrNothingToChange, false, true},
		"no company name":   {application.ErrNoCompany, false, true},
		"already the same":  {application.ErrSameApplication, false, true},
		"cannot join":       {company.ErrCannotJoin, false, true},
		"busy":              {command.ErrBusy, false, true},
		"with more text":    {fmt.Errorf("sorry: %w", command.ErrBusy), false, true},
		"something else":    {errors.New("the database is down"), false, false},
	} {
		t.Run(name, func(t *testing.T) {
			if IsNotFound(tt.err) != tt.notFound || IsRefused(tt.err) != tt.refused {
				t.Errorf("got %v and %v", IsNotFound(tt.err), IsRefused(tt.err))
			}
		})
	}
}
