// Package queue asks for the parts of long work, one after the other.
package queue

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	tasksURL = "https://cloudtasks.googleapis.com/v2/"
	// Only answers inside Google Cloud, with a key for the account that the app runs as.
	keyURL = "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token"
)

// Google is Cloud Tasks. It sends a request to this app for every part, and again when that fails.
type Google struct {
	Internet *http.Client
	Name     string // projects/…/locations/…/queues/…
	AppURL   string
	Sign     func(path string) (header, value string, err error)
}

func Path(taskID string, part int) string {
	return "/queue/" + taskID + "/" + strconv.Itoa(part)
}

func (q *Google) Add(ctx context.Context, taskID string, part int) error {
	path := Path(taskID, part)
	header, signature, err := q.Sign(path)
	if err != nil {
		return err
	}
	key, err := q.key(ctx)
	if err != nil {
		return fmt.Errorf("key for the queue: %w", err)
	}
	message, err := json.Marshal(map[string]any{"task": map[string]any{"httpRequest": map[string]any{
		"httpMethod": http.MethodPost, "url": q.AppURL + path, "headers": map[string]string{header: signature},
	}}})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(context.WithoutCancel(ctx), http.MethodPost, tasksURL+q.Name+"/tasks", bytes.NewReader(message))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+key)
	request.Header.Set("Content-Type", "application/json")
	return q.send(request, &struct{}{})
}

func (q *Google) key(ctx context.Context) (string, error) {
	request, err := http.NewRequestWithContext(context.WithoutCancel(ctx), http.MethodGet, keyURL, http.NoBody)
	if err != nil {
		return "", err
	}
	request.Header.Set("Metadata-Flavor", "Google")
	var answer struct {
		Key string `json:"access_token"`
	}
	err = q.send(request, &answer)
	return answer.Key, err
}

func (q *Google) send(request *http.Request, into any) error {
	response, err := q.Internet.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the queue answered %s: %s", response.Status, strings.TrimSpace(string(content)))
	}
	return json.Unmarshal(content, into)
}
