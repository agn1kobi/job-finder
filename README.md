# Job finder

Finds and tracks jobs in the Netherlands at companies that can sponsor a highly skilled
migrant (HSM) visa. The goal is one tool for the whole search, from the list of sponsors
to the final answer.

## The steps

| Step | What it does | Command |
| --- | --- | --- |
| 1. Sponsors | Goes through the IND register of recognised sponsors and looks for their jobs pages | `register`, `search` |
| 2. Roles | Keeps the jobs with a role I want | `jobs` |
| 3. Apply | Links to jobs I have not applied to. I apply on the company's site and click Applied, so I never apply twice | `jobs`, `web` |
| 4. Follow up | Reads my email to keep the status of each application up to date. Check what it found before you add `-save` | `mail` |
| 5. Overview | Shows my applications, to sort them and change their status | `web` |

The roles I want, best match first: software, frontend and DevOps, data, embedded,
PLC and SCADA. `internal/vacancy/roles.go` holds the exact rules, including which levels fit.

## Use it

You need Go 1.27 or newer.

```
go run ./cmd/job-finder web              # open your applications as a page in the browser
go run ./cmd/job-finder jobs             # show 15 new jobs
go run ./cmd/job-finder jobs -n 5 -save  # show 5 and add them to the log, so they never come back
go run ./cmd/job-finder register         # save the sponsor register to data/register.csv
go run ./cmd/job-finder search -n 500    # look for the jobs pages of the next 500 sponsors
go run ./cmd/job-finder mail             # show what your email says about your applications
go run ./cmd/job-finder mail -save       # write that to the log
go test ./...                 # run all tests
./check.sh                              # check the format, vet, tests and dead code
```

Your log is `data/application-log.csv`. Git ignores `data/`, so put your own log there once.
Without `-save` nothing is written. Each save keeps the previous log as `application-log.csv.bak`.

## Where the code is

Start at `cmd/job-finder/main.go`: it reads the command and calls one of these packages.

| Package in `internal/` | What it does | Uses |
| --- | --- | --- |
| `vacancy` | What a job is, and which roles, companies and places fit | |
| `webpage` | Reads pages from the internet | |
| `board` | Reads the jobs on job sites and careers pages | `vacancy`, `webpage` |
| `search` | Downloads the register and finds the jobs pages of sponsors | `board` |
| `mail` | Reads Gmail and works out what each email means | `vacancy` |
| `applog` | The application log: what you saw, applied to, and the result | `vacancy`, `mail` |
| `web` | The page in the browser | `applog`, `board`, `search` |
| `fakeweb` | Answers web requests in tests | |

Run every command from the top folder of the project, because the paths to `data/` and
`boards.csv` start there.

GitHub checks every pull request: `check.sh`, golangci-lint with the rules in `.golangci.yml`,
known security bugs with govulncheck, and passwords or keys with gitleaks.

## The page

`go run ./cmd/job-finder web` prints an address to open, and only this computer can reach it. You can filter
and sort your applications, open a job, and change its status with a button. "Find new jobs"
does the same as `jobs -save`. Every button saves to the log straight away.

"This is wrong" saves a note in `data/flags.csv`. Later, ask Claude Code to go through that file.

In `internal/`, `applog/status.go` holds the rules (which group a row is in, what each button changes), `web/web.go`
answers the browser, and `web/web.html` is the page. The page also reads the log again on each
click, but a click while `mail -save` or `jobs -save` downloads is safe. Only a click at the
very moment they save can get lost.

## Search the whole register

`register` saves the list of sponsors, and `search` looks for their jobs pages. Each search goes
on where the last one stopped, technical company names first. The results are in
`data/companies.csv`, and `jobs` and the page use them straight away.

For each company, `search.go` guesses the web address from the name, follows links such as
"Vacatures" and "Careers", and looks for a job site it can read (`board.go` and `feeds.go`).
Otherwise `page.go` reads the links on the company's own page.

Know the limits:

- The register has no web addresses. A company whose address does not look like its name is missed.
- A guess can be another company with the same name. The page warns you, unless the website shows
  the KvK number from the register.
- Pages that need JavaScript to show their jobs look empty.
- Jobs from a company's own page have no date, so they get a third of the list at most when
  there are enough others.

To check a company again, remove its line from `data/companies.csv`.

## How a job gets on the list

1. `boards.csv` names the companies and their job boards. Add a line to follow another company.
2. `internal/board` reads all boards at the same time and turns each format into the same `Job`.
3. `vacancy/place.go` drops jobs outside the Netherlands and jobs that are not technical.
4. `applog/pick.go` drops jobs that are in the log or whose level does not fit, and sorts the rest.

`roles.go` decides the kind and level of a role from its title. `names.go` decides when two
company names mean the same company. Most surprises on the list start in one of those two.

## When the log and an email disagree

Email is the best source of truth. Applications made on LinkedIn from the middle of November
were all marked as applied on 29 December 2026, so that date in the log is the day of the click.
For those rows, `mail` accepts results from 15 November on, and a confirmation email replaces the
date with the real one. The rule is in `internal/applog/track.go`.

`mail` reads one month back unless you say otherwise. To include all of those emails, run
`go run ./cmd/job-finder mail -since 2026-11-15`.

A button you click on the page still wins over older emails.

## Let it read your Gmail

The app only asks for permission to read. You set this up once:

1. In [Google Cloud](https://console.cloud.google.com/), make a project and enable the Gmail API.
2. Set up the consent screen as External, and add your own address as a test user.
3. Create an OAuth client of type "Desktop app" and download its JSON file.
4. Save the file as `data/credentials.json` and run `go run ./cmd/job-finder mail`.

While the Google project is in testing, the sign-in ends after 7 days. The app then asks again.

In `internal/`, `mail/gmail.go` signs in and downloads, `mail/mail.go` works out what an email means, and `applog/track.go`
puts the result in the log. When it is not clear which application
an email is about, `mail` lists it for you to check instead of guessing. `applog/match.go` decides that.

Google limits how many emails an app can read each minute, so `mail` pauses when there are many.
