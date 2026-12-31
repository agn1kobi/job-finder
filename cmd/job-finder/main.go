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

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/web"
)

const usage = `Usage: job-finder <command>

  jobs [-n 15] [-save]   show new jobs, newest first; -save adds them to the log
  sync [-since 2026-11-10] [-every 1h]
                         store new emails in the database; -every keeps it running
  mail [-since 2026-12-01] [-save]
                         read results from your email; -save writes them to the log
  web [-port 8080]       open your applications as a page in the browser
  register               download the sponsor register to data/register.csv
  search [-n 500]        look for the jobs pages of the next companies on the register
`

const (
	logPath      = "data/application-log.csv"
	registerPath = "data/register.csv"
	boardsPath   = "boards.csv"
	foundPath    = "data/companies.csv"
	flagsPath    = "data/flags.csv"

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
	case "jobs":
		limit := flags.Int("n", 15, "how many jobs to show")
		save := flags.Bool("save", false, "add the jobs to the log")
		flags.Parse(rest)
		return showJobs(client, *limit, *save)
	case "sync":
		since := dayFlag(flags, firstEmail)
		every := flags.Duration("every", 0, "look again after this time, such as 1h")
		flags.Parse(rest)
		return syncMail(ctx, *since, *every)
	case "mail":
		since := dayFlag(flags, time.Now().AddDate(0, -1, 0).Format(time.DateOnly))
		save := flags.Bool("save", false, "write the results to the log")
		flags.Parse(rest)
		return trackMail(ctx, *since, *save)
	case "web":
		port := flags.Int("port", 8080, "port on this computer")
		flags.Parse(rest)
		return openPage(client, *port)
	case "search":
		limit := flags.Int("n", 500, "how many companies to check")
		flags.Parse(rest)
		return searchSponsors(client, *limit)
	case "register":
		flags.Parse(rest)
		return search.DownloadRegister(client, registerPath)
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}

// openPage is the web command.
func openPage(client *http.Client, port int) error {
	boards, err := board.ReadList(boardsPath)
	if err != nil {
		return err
	}
	files := web.Files{Log: logPath, Flags: flagsPath, Found: foundPath}
	return web.Serve(client, files, boards, port)
}

// searchSponsors is the search command.
func searchSponsors(client *http.Client, limit int) error {
	if limit < 1 {
		return fmt.Errorf("-n must be at least 1")
	}
	client.Timeout = 10 * time.Second // most guessed addresses do not exist
	files := search.Files{Register: registerPath, Boards: boardsPath, Found: foundPath}
	return search.Sponsors(client, files, limit)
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
