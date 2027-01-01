package query

import "context"

// Work is the last time that something long was started, for each kind.
type Work struct {
	Kind    string
	Running bool
	Waiting bool // for its turn in the queue
	Done    int
	Total   int
	Found   int
	Problem string
	Silent  bool // it runs, but nothing was heard of it for a while
}

func (q *Queries) Work(ctx context.Context) ([]Work, error) {
	tasks, err := q.Tasks.Latest(ctx)
	if err != nil {
		return nil, err
	}
	var all []Work
	for _, task := range tasks {
		all = append(all, Work{
			Kind: string(task.Kind), Running: task.IsRunning(), Waiting: task.Waiting, Done: task.Done, Total: task.Total,
			Found: task.Found, Problem: task.Problem, Silent: task.IsLost(q.Now()),
		})
	}
	return all, nil
}
