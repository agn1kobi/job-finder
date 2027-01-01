package queue

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func googleWith(answer fakeweb.Func) *Google {
	return &Google{
		Internet: &http.Client{Transport: answer}, Name: "projects/p/locations/l/queues/q", AppURL: "https://app.example",
		Sign: func(path string) (header, value string, err error) { return "X-Signature", "signed " + path, nil },
	}
}

func TestGoogleGetsTheAddressAndTheSignatureOfThePart(t *testing.T) {
	var sent string
	err := googleWith(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			sent = r.Header.Get("Authorization") + " " + r.URL.Path + " " + string(body)
		}
		fmt.Fprint(w, `{"access_token": "key"}`)
	}).Add(context.Background(), "id", 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Bearer key", "/v2/projects/p/locations/l/queues/q/tasks", `"url":"https://app.example/queue/id/3"`, `"X-Signature":"signed /queue/id/3"`} {
		if !strings.Contains(sent, want) {
			t.Errorf("no %s in %s", want, sent)
		}
	}
}

func TestGoogleRefuses(t *testing.T) {
	err := googleWith(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "no permission", http.StatusForbidden) }).Add(context.Background(), "id", 0)
	if err == nil || !strings.Contains(err.Error(), "no permission") {
		t.Errorf("got %v", err)
	}
}

func TestLocalTriesAgain(t *testing.T) {
	done, tries := make(chan int), 0
	queue := &Local{Pause: time.Microsecond, Do: func(_ context.Context, _ string, part int) error {
		if tries++; tries < 3 {
			return errors.New("down")
		}
		done <- part
		return nil
	}}
	if err := queue.Add(context.Background(), "id", 7); err != nil {
		t.Fatal(err)
	}
	if part := <-done; part != 7 {
		t.Errorf("got part %d", part)
	}
}
