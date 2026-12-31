// Job finder finds new jobs at companies on the Dutch register of recognised
// sponsors. Run it without arguments to see the commands.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/backup"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/web"
)

const usage = `Usage: job-finder <command>

  fetch [-add 15] [-every 24h]
                         download the jobs of all companies; -add puts the best new
                         ones in the log, -every keeps it running
  jobs [-n 15] [-save]   show new jobs, newest first; -save adds them to the log
  sync [-since 2026-11-10] [-every 1h]
                         store new emails in the database; -every keeps it running
  mail [-since 2026-12-01] [-save]
                         read results from your email; -save writes them to the log
  web [-port 8080]       open your applications as a page in the browser
  register               download the sponsor register
  backup                 copy the database to a file, and test that it restores
  restore <file>         put a backup into an empty database
  search [-n 500]        look for the jobs pages of the next companies on the register
`

const (
	boardsPath = "boards.csv" // the boards you chose yourself

	credentialsPath = "data/credentials.json"
	tokenPath       = "data/token.json" //nolint:gosec // a path, not the token
)

// firstEmail is the day from which we keep your email.
const firstEmail = "2026-11-10"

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
	case "fetch":
		add := flags.Int("add", 0, "how many of the best new jobs to add to the log")
		every := flags.Duration("every", 0, "download again after this time, such as 24h")
		flags.Parse(rest)
		return repeat(*every, func() error {
			return withDatabase(ctx, func(pool *pgxpool.Pool) error { return fetchJobs(ctx, client, pool, max(0, *add)) })
		})
	case "jobs":
		limit := flags.Int("n", 15, "how many jobs to show")
		save := flags.Bool("save", false, "add the jobs to the log")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return showJobs(ctx, pool, *limit, *save) })
	case "sync":
		since := dayFlag(flags, firstEmail)
		every := flags.Duration("every", 0, "look again after this time, such as 1h")
		flags.Parse(rest)
		return repeat(*every, func() error {
			return withDatabase(ctx, func(pool *pgxpool.Pool) error { return download(ctx, pool, *since) })
		})
	case "mail":
		since := dayFlag(flags, time.Now().AddDate(0, -1, 0).Format(time.DateOnly))
		save := flags.Bool("save", false, "write the results to the log")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return trackMail(ctx, pool, *since, *save) })
	case "web":
		port := flags.Int("port", 8080, "port on this computer")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return openPage(pool, *port) })
	case "search":
		limit := flags.Int("n", 500, "how many companies to check")
		flags.Parse(rest)
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return searchSponsors(ctx, client, pool, *limit) })
	}
	flags.Parse(rest)
	return runSimple(ctx, client, command, flags.Arg(0))
}

// runSimple runs the commands without options.
func runSimple(ctx context.Context, client *http.Client, command, argument string) error {
	switch command {
	case "backup":
		return withDatabase(ctx, func(pool *pgxpool.Pool) error { return makeBackup(ctx, pool) })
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

// withDatabase opens the database for one command, and closes it after.
func withDatabase(ctx context.Context, command func(*pgxpool.Pool) error) error {
	pool, err := database.Open(ctx, database.URL())
	if err != nil {
		return err
	}
	defer pool.Close()
	return command(pool)
}

// repeat runs a command once, or keeps running it with a pause of every.
func repeat(every time.Duration, command func() error) error {
	for {
		err := command()
		if every == 0 {
			return err
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "job-finder:", err) // the next round may work again
		}
		time.Sleep(every)
	}
}

// openPage is the web command.
func openPage(pool *pgxpool.Pool, port int) error {
	return web.New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool)).Serve(port)
}

// searchSponsors is the search command.
func searchSponsors(ctx context.Context, client *http.Client, pool *pgxpool.Pool, limit int) error {
	if limit < 1 {
		return fmt.Errorf("-n must be at least 1")
	}
	boards, err := board.ReadList(boardsPath)
	if err != nil {
		return err
	}
	client.Timeout = 10 * time.Second // most guessed addresses do not exist
	return search.Sponsors(ctx, client, search.NewStore(pool), boards, limit)
}

// dayFlag adds -since, a day like 2026-12-31 that starts at midnight here.
func dayFlag(flags *flag.FlagSet, day string) *time.Time {
	since := new(time.Time)
	read := func(text string) (err error) {
		*since, err = time.ParseInLocation(time.DateOnly, text, time.Local)
		return err
	}
	if err := read(day); err != nil {
		panic(err) // the default is ours, so this is a mistake in the code
	}
	flags.Func("since", "first day to read, such as "+day, read)
	return since
}
