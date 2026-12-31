package gmail

import (
	"context"
	"errors"
	"net/http"

	"golang.org/x/oauth2"
)

const ReadOnly = "https://www.googleapis.com/auth/gmail.readonly"

var ErrSignInEnded = errors.New("the Gmail sign-in has ended, so connect Gmail again")

func NewClient(ctx context.Context, config *oauth2.Config, token *oauth2.Token) (*http.Client, error) {
	fresh, err := config.TokenSource(ctx, token).Token()
	if hasEnded(err) {
		return nil, ErrSignInEnded
	}
	if err != nil {
		return nil, err
	}
	return config.Client(ctx, fresh), nil
}

// Only this refusal means "connect again". Being offline does not, and neither
// does a problem at Google.
func hasEnded(err error) bool {
	var refused *oauth2.RetrieveError
	return errors.As(err, &refused) && refused.ErrorCode == "invalid_grant"
}
