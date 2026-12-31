package web

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
)

//go:embed health.html
var healthHTML string

var healthTemplate = template.Must(template.New("health").Parse(healthHTML))

// The same limits as in check.sh and .golangci.yml.
var limits = map[string]int{"Complexity": 10, "FileLines": 400}

const leastCoverage = 65.0

type section struct {
	Title    string
	Wait     string
	template string
	measure  func(context.Context) (any, error)
}

type measured struct {
	Data   any
	Err    error
	Limits map[string]int
	Least  float64
}

func (web *Server) showHealth(w http.ResponseWriter, r *http.Request) {
	code := web.code
	web.stream(w, r, []section{
		{"How big is the code?", "Counting lines", "size", func(context.Context) (any, error) { return code.Size() }},
		{"Which functions are hardest to follow?", "Reading all functions", "complexity", func(ctx context.Context) (any, error) { return code.Complexity(ctx) }},
		{"Which packages have an update?", "Asking for new versions", "updates", func(ctx context.Context) (any, error) { return code.Updates(ctx) }},
		{"Are there known security holes?", "Comparing with the list of known holes", "vulnerabilities", func(ctx context.Context) (any, error) { return code.Vulnerabilities(ctx) }},
		{"Do the tests pass, and how much of the code do they run?", "Running all tests", "coverage", func(ctx context.Context) (any, error) { return code.Coverage(ctx) }},
		{"Do the tests notice mistakes?", "Listing the packages", "mistakes", func(context.Context) (any, error) { return code.Packages() }},
	})
}

func (web *Server) makeMistakes(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("package")
	web.stream(w, r, []section{{
		"Do the tests of " + name + " notice mistakes?", "Making small mistakes on purpose and running the tests for each one. This can take minutes", "survived",
		func(ctx context.Context) (any, error) { return web.code.Mistakes(ctx, name) },
	}})
}

// stream measures everything at once and sends each part when it is ready.
func (web *Server) stream(w http.ResponseWriter, r *http.Request, sections []section) {
	if !web.code.Available() {
		http.Error(w, "This page only works on a computer with the code and Go on it.", http.StatusNotFound)
		return
	}
	// Two measurements at once would slow each other down, and the tests can then fail on time.
	select {
	case web.measuring <- struct{}{}:
		defer func() { <-web.measuring }()
	case <-r.Context().Done():
		return
	}
	results := measureAll(r.Context(), sections)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	sendPart(w, "top", nil)
	for i, s := range sections {
		sendPart(w, "wait", s)
		result := <-results[i]
		if result.Err != nil {
			sendPart(w, "failed", result)
		} else {
			sendPart(w, s.template, result)
		}
	}
	sendPart(w, "bottom", nil)
}

func measureAll(ctx context.Context, sections []section) []chan measured {
	results := make([]chan measured, len(sections))
	for i, s := range sections {
		results[i] = make(chan measured, 1)
		go func() {
			data, err := s.measure(ctx)
			results[i] <- measured{data, err, limits, leastCoverage}
		}()
	}
	return results
}

func sendPart(w http.ResponseWriter, name string, data any) {
	if err := healthTemplate.ExecuteTemplate(w, name, data); err != nil {
		fmt.Fprintln(os.Stderr, "health page:", err)
	}
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}
