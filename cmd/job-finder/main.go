package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/app"
	"github.com/agn1kobi/job-finder/internal/backup"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/collect"
	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/gmailkey"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/login"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/web"
)

const usage = `Usage: job-finder <command>

  serve                  the app, only for the owner after a Google sign-in
  migrate                bring the tables up to date, which "serve" does not do
  web [-port 8080]       try the app on this computer, without a sign-in
  register               download the sponsor register
  search [-n 500]        look for the jobs pages of the next companies on the register
  restore <file>         put a backup into an empty database
`

const boardsPath = "boards.csv"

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
	case "web":
		port := flags.Int("port", 8080, "port on this computer")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error {
			return web.New(app.New(pool, newCollector(pool, client, noGmail))).Serve(*port)
		})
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

func newCollector(pool *pgxpool.Pool, client *http.Client, gmail func(context.Context) (*http.Client, error)) *collect.Collector {
	return &collect.Collector{
		Pool: pool, Internet: client, Gmail: gmail, GmailURL: mail.GmailURL, Boards: boardsPath, Since: firstEmail,
	}
}

func noGmail(context.Context) (*http.Client, error) {
	return nil, errors.New("reading Gmail only works online")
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
	gmail := func(ctx context.Context) (*http.Client, error) {
		token, err := keys.Load(ctx)
		if err != nil {
			return nil, err
		}
		return mail.NewClient(ctx, config.OAuth(), token)
	}
	guard := login.New(config, client, keys)
	return web.New(app.New(pool, newCollector(pool, client, gmail))).ServeOnline(ctx, cmp.Or(os.Getenv("PORT"), "8080"), guard, keys)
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
