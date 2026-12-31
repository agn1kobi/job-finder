package gmail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func FuzzFetchMessage(f *testing.F) {
	f.Add(`{"internalDate": "1796725434000", "payload": {"mimeType": "text/plain", "body": {"data": "SGVsbG8="}}}`)
	f.Add(`{"internalDate": "1", "payload": {"parts": [{"mimeType": "text/html", "body": {"data": "PGI-SGk8L2I-"}}, {"parts": [{}]}]}}`)
	f.Add(`{"internalDate": "x", "payload": null}`)
	f.Fuzz(func(t *testing.T, answer string) {
		client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, answer) })}
		message, err := fetchMessage(context.Background(), client, "https://gmail.example", "id")
		if err == nil && (message.Email.ID != "id" || !json.Valid(message.Raw)) {
			t.Errorf("got %+v", message)
		}
	})
}
