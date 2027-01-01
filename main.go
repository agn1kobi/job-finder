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

	"github.com/agn1kobi/job-finder/internal/application/command"
	"github.com/agn1kobi/job-finder/internal/application/query"
	"github.com/agn1kobi/job-finder/internal/domain/work"
	"github.com/agn1kobi/job-finder/internal/infrastructure/backup"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
	"github.com/agn1kobi/job-finder/internal/infrastructure/gmail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/gmailkey"
	"github.com/agn1kobi/job-finder/internal/infrastructure/jobsite"
	"github.com/agn1kobi/job-finder/internal/infrastructure/queue"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/infrastructure/search"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
	"github.com/agn1kobi/job-finder/internal/presentation/login"
	"github.com/agn1kobi/job-finder/internal/presentation/web"
)

const usage = `Usage: job-finder <command>

  serve                  the app, only for the owner after a Google sign-in
  migrate                bring the tables up to date, which "serve" does not do
  web [-port 8080]       try the app on this computer, without a sign-in
  restore <file>         put a backup into an empty database
`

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
	name, rest := args[0], args[1:]
	flags := flag.NewFlagSet(name, flag.ExitOnError)
	port := flags.Int("port", 8080, "port on this computer")
	flags.Parse(rest)
	switch name {
	case "web":
		return withDatabase(ctx, func(pool *pgxpool.Pool) error {
			return newServer(pool, client, noGmail, nil).Serve(*port)
		})
	case "serve":
		return serveOnline(ctx, client)
	case "migrate":
		return withDatabase(ctx, func(*pgxpool.Pool) error { return nil })
	case "restore":
		return backup.Restore(ctx, database.URL(), flags.Arg(0))
	}
	return fmt.Errorf("unknown command %q\n\n%s", name, usage)
}

func newServer(pool *pgxpool.Pool, client *http.Client, connect func(context.Context) (*http.Client, error), online work.Queue) *web.Server {
	applications, companies := repository.NewApplications(pool), repository.NewCompanies(pool)
	jobs, runs, tasks := repository.NewJobs(pool), repository.NewRuns(pool), repository.NewTasks(pool)
	letters := repository.NewLetters(pool)
	commands := &command.Commands{
		Now: time.Now, Applications: applications, Companies: companies, Jobs: jobs, Emails: repository.NewEmails(pool), Runs: runs, Tasks: tasks, Letters: letters,
		Inbox:    &gmail.Account{Connect: connect, Address: gmail.URL, Since: firstEmail},
		JobSites: jobsite.Sites{Internet: webpage.NewPatientClient(5, 10*time.Second, 30*time.Second)}, JobPages: jobsite.Pages{Internet: client}, Backups: backup.Maker{Pool: pool},
		Register: search.Register{Internet: client}, Websites: search.NewWebsites(),
	}
	commands.Queue = cmp.Or[work.Queue](online, &queue.Local{Do: commands.DoPart, Pause: time.Second})
	queries := &query.Queries{Now: time.Now, Applications: applications, CompanyStore: companies, Jobs: jobs, Runs: runs, Tasks: tasks, Letters: letters}
	return web.New(commands, queries)
}

func noGmail(context.Context) (*http.Client, error) {
	return nil, errors.New("reading Gmail only works online")
}

func withDatabase(ctx context.Context, work func(*pgxpool.Pool) error) error {
	pool, err := database.Open(ctx, database.URL())
	if err != nil {
		return err
	}
	defer pool.Close()
	return work(pool)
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
	connect := func(ctx context.Context) (*http.Client, error) {
		token, err := keys.Load(ctx)
		if err != nil {
			return nil, err
		}
		return gmail.NewClient(ctx, config.OAuth(), token)
	}
	guard := login.New(config, client, keys)
	parts := &queue.Google{Internet: client, Name: os.Getenv("WORK_QUEUE"), AppURL: config.PublicURL, Sign: config.SignForQueue}
	return newServer(pool, client, connect, parts).ServeOnline(ctx, cmp.Or(os.Getenv("PORT"), "8080"), guard, keys)
}
