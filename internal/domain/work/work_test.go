package work

import (
	"errors"
	"testing"
	"time"
)

var now = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func TestAccept(t *testing.T) {
	tests := map[string]struct {
		task Task
		part int
		todo bool
		err  error
	}{
		"the next part":        {Task{Part: 2}, 2, true, nil},
		"a part that was done": {Task{Part: 2}, 1, false, nil},
		"a part too early":     {Task{Part: 2}, 3, false, ErrTooEarly},
		"after the end":        {Task{Part: 2, FinishedAt: &now}, 2, false, nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if todo, err := tt.task.Accept(tt.part); todo != tt.todo || !errors.Is(err, tt.err) {
				t.Errorf("got %v and %v", todo, err)
			}
		})
	}
}

func TestFailTriesAgain(t *testing.T) {
	task := Task{}
	task.Fail(errors.New("down"), now)
	if !task.IsRunning() || task.Problem != "down" {
		t.Errorf("got %+v", task)
	}
}

func TestFailGivesUp(t *testing.T) {
	task := Task{Tries: maxTries - 1}
	task.Fail(errors.New("down"), now)
	if task.IsRunning() {
		t.Error("it still runs")
	}
}

func TestNextPartForgetsTheProblem(t *testing.T) {
	task := Task{Tries: 3, Problem: "down"}
	task.NextPart()
	if task != (Task{Part: 1}) {
		t.Errorf("got %+v", task)
	}
}

func TestIsLost(t *testing.T) {
	tests := map[string]struct {
		task Task
		want bool
	}{
		"just heard of":  {Task{TouchedAt: now.Add(-time.Minute)}, false},
		"silent":         {Task{TouchedAt: now.Add(-time.Hour)}, true},
		"finished since": {Task{TouchedAt: now.Add(-time.Hour), FinishedAt: &now}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tt.task.IsLost(now); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
}
