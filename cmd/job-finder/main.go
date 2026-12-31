// Job finder finds new jobs at companies on the Dutch register of recognised
// sponsors. Run it without arguments to see the commands.
package main

import (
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
  mail [-since 2026-12-01] [-save]
                         read results from Gmail; -save writes them to the log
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
	client := &http.Client{Timeout: 30 * time.Second}
	command, rest := args[0], args[1:]
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	switch command {
	case "jobs":
		limit := flags.Int("n", 15, "how many jobs to show")
		save := flags.Bool("save", false, "add the jobs to the log")
		flags.Parse(rest)
		return showJobs(client, *limit, *save)
	case "mail":
		since := flags.String("since", time.Now().AddDate(0, -1, 0).Format(time.DateOnly), "first day to read")
		save := flags.Bool("save", false, "write the results to the log")
		flags.Parse(rest)
		first, err := time.Parse(time.DateOnly, *since)
		if err != nil {
			return fmt.Errorf("-since: %w", err)
		}
		return trackMail(first, *save)
	case "web":
		port := flags.Int("port", 8080, "port on this computer")
		flags.Parse(rest)
		boards, err := board.ReadList(boardsPath)
		if err != nil {
			return err
		}
		files := web.Files{Log: logPath, Flags: flagsPath, Found: foundPath}
		return web.Serve(client, files, boards, *port)
	case "search":
		limit := flags.Int("n", 500, "how many companies to check")
		flags.Parse(rest)
		if *limit < 1 {
			return fmt.Errorf("-n must be at least 1")
		}
		client.Timeout = 10 * time.Second // most guessed addresses do not exist
		files := search.Files{Register: registerPath, Boards: boardsPath, Found: foundPath}
		return search.Sponsors(client, files, *limit)
	case "register":
		flags.Parse(rest)
		return search.DownloadRegister(client, registerPath)
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}
