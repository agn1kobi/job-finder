// Job finder finds new jobs at companies on the Dutch register of recognised
// sponsors. Run it without arguments to see the commands.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

const usage = `Usage: job-finder <command>

  jobs [-n 15] [-save]   show new jobs, newest first; -save adds them to the log
  register               download the sponsor register to data/register.csv
`

const (
	logPath      = "data/application-log.csv"
	registerPath = "data/register.csv"
	boardsPath   = "boards.csv"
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
	case "register":
		flags.Parse(rest)
		return downloadRegister(client)
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}
