package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/backup"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/gmailkey"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/login"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/web"
)

const usage = `Usage: job-finder <command>

  fetch                  download the jobs of all companies
  jobs [-n 15] [-save]   show new jobs, newest first; -save adds them to the log
  sync [-since 2026-11-10]
                         store new emails in the database
  web [-port 8080]       open your applications as a page in the browser
  serve                  the same page on a server, only for the owner after a Google sign-in
  migrate                bring the tables up to date, which "serve" does not do
  register               download the sponsor register
  backup                 copy the database to a file, and test that it restores
  restore <file>         put a backup into an empty database
  search [-n 500]        look for the jobs pages of the next companies on the register
`

const (
	boardsPath = "boards.csv"

	credentialsPath = "data/credentials.json"
	tokenPath       = "data/token.json" //nolint:gosec // a path, not the token
)

var firstEmail = time.Date(2026, 11, 10, 0, 0, 0, 0, time.Local)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "job-finder:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	ctx := context.Background()
	client := &http.Client{Timeout: 30 * time.Second}
	command, rest := args[0], args[1:]
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	switch command {
	case "jobs":
		limit := flags.Int("n", 15, "how many jobs to show")
		save := flags.Bool("save", false, "add the jobs to the log")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return showJobs(ctx, pool, *limit, *save) })
	case "sync":
		flags.Func("since", "first day to read, such as "+firstEmail.Format(time.DateOnly), readDay(&firstEmail))
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return syncEmail(ctx, newCollector(pool, client)) })
	case "web":
		port := flags.Int("port", 8080, "port on this computer")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return web.New(pool, newCollector(pool, client)).Serve(*port) })
	case "search":
		limit := flags.Int("n", 500, "how many companies to check")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return searchSponsors(ctx, client, pool, *limit) })
	}
	flags.Parse(rest)
	return runSimple(ctx, client, command, flags.Arg(0))
}

func runSimple(ctx context.Context, client *http.Client, command, argument string) error {
	switch command {
	case "fetch":
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return fetchJobs(ctx, newCollector(pool, client)) })
	case "backup":
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return makeBackup(ctx, pool) })
	case "serve":
		return serveOnline(ctx, client)
	case "migrate":
		return withDatabase(ctx, func(*pgxpool.Pool) error { return nil })
	case "restore":
		return backup.Restore(ctx, database.URL(), argument)
	case "register":
		return withDatabase(ctx, func(pool *pgxpool.Pool) error {
			return health.NewStore(pool).Record(ctx, health.Register, func() (health.Result, error) {
				count, err := search.DownloadRegister(ctx, client, search.NewStore(pool))
				return health.Result{Found: count}, err
			})
		})
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}

func withDatabase(ctx context.Context, command func(*pgxpool.Pool) error) error {
	pool, err := database.Open(ctx, database.URL())
	if err != nil {
		return err
	}
	defer pool.Close()
	return command(pool)
}

// The user that the server has cannot change tables, so "migrate" does that before it.
func serveOnline(ctx context.Context, client *http.Client) error {
	config, err := login.ReadConfig(os.Getenv)
	if err != nil {
		return err
	}
	pool, err := database.Connect(ctx, database.URL())
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	keys, err := gmailkey.NewStore(pool, config.Key)
	if err != nil {
		return err
	}
	collector := newCollector(pool, client)
	collector.Gmail = func(ctx context.Context) (*http.Client, error) {
		token, err := keys.Load(ctx)
		if err != nil {
			return nil, err
		}
		return mail.NewClient(ctx, config.OAuth(), token)
	}
	guard := login.New(config, client, keys)
	return web.New(pool, collector).ServeOnline(ctx, cmp.Or(os.Getenv("PORT"), "8080"), guard, login.ConnectPath)
}

func searchSponsors(ctx context.Context, client *http.Client, pool *pgxpool.Pool, limit int) error {
	if limit < 1 {
		return fmt.Errorf("-n must be at least 1")
	}
	boards, err := board.ReadList(boardsPath)
	if err != nil {
		return err
	}
	client.Timeout = 10 * time.Second
	return search.Sponsors(ctx, client, search.NewStore(pool), boards, limit)
}

func readDay(day *time.Time) func(string) error {
	return func(text string) (err error) {
		*day, err = time.ParseInLocation(time.DateOnly, text, time.Local)
		return err
	}
}
