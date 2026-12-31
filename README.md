# Job finder

Finds and tracks jobs in the Netherlands at companies that can sponsor a highly skilled
migrant (HSM) visa. The goal is one tool for the whole search, from the list of sponsors
to the final answer.

## The steps

| Step | What it does | Where |
| --- | --- | --- |
| 1. Sponsors | Goes through the IND register of recognised sponsors and looks for their jobs pages | `register`, `search` |
| 2. Roles | Downloads the jobs and keeps those with a role I want | "Find new jobs" |
| 3. Apply | Links to jobs I have not applied to. I apply on the company's site and click Applied, so I never apply twice | the page |
| 4. Follow up | Reads my email and proposes changes to my applications. Nothing changes until I accept it | "Check email" |
| 5. Overview | Shows my applications, to sort them and change their status | the page |

The roles I want, best match first: software, frontend and DevOps, data, embedded,
PLC and SCADA. `internal/vacancy/roles.go` holds the exact rules, including which levels fit.

## Use it

The app is at https://job-finder-647478851672.europe-west3.run.app, and only its owner can sign in. Click
"Connect Gmail" once. Nothing runs by itself: you click "Check email", "Find new jobs" or "Make a backup".

## Change it

You need Go 1.27 or newer, and Docker for a database to try things with. It is not the real one:

```
docker compose up -d --wait
go run ./cmd/job-finder web   # try the app at http://localhost:8080, without a sign-in and without Gmail
go test ./...                 # run all tests
./check.sh                    # check the format, vet, tests and dead code
```

## Where the code is

[docs/design.md](docs/design.md) says where new code goes, and [docs/testing.md](docs/testing.md) which tests it needs.

Start at `cmd/job-finder/main.go`: it reads the command and calls one of these packages.

| Package in `internal/` | What it does | Uses |
| --- | --- | --- |
| `vacancy` | What a job is, and which roles, companies and places fit | |
| `webpage` | Reads pages from the internet | |
| `board` | Reads the jobs on job sites and careers pages | `vacancy`, `webpage` |
| `search` | Downloads the register and finds the jobs pages of sponsors | `board` |
| `joblist` | Keeps the jobs of all boards in the database | `board` |
| `mail` | Downloads from Gmail and works out what each email means | `vacancy` |
| `collect` | The work behind the buttons: check email, find jobs, make a backup | `inbox`, `applog`, `search`, `joblist`, `backup`, `health` |
| `database` | Connects to Postgres and makes the tables | |
| `health` | Remembers how each download went, and says when data is old | |
| `codehealth` | Measures the code and its tests | |
| `backup` | Copies the database to a file, and puts it back | |
| `inbox` | Keeps a copy of your email in the database | `mail` |
| `applog` | Your applications: what you saw, applied to, and the result | `vacancy`, `mail` |
| `login` | Lets only the owner in, with a Google sign-in, and connects Gmail | `mail` |
| `gmailkey` | Keeps the key to Gmail in the database, encrypted | |
| `app` | Everything you can do and see: commands change something and return it or its id, queries only read | `applog`, `search`, `joblist`, `health` |
| `web` | The pages in the browser. It asks `app`, and never the database | `app`, `codehealth` |
| `fakeweb`, `testdb` | A small web and an empty database for tests | |

Run every command from the top folder of the project, because the path to `boards.csv`
starts there.

GitHub checks every pull request: `check.sh`, golangci-lint with the rules in `.golangci.yml`,
known security bugs with govulncheck, and passwords or keys with gitleaks. The rules also say
which package may use which, and how long a function or file may get.

`check.sh` measures how much of the code the tests run, and fails when it is too little.
http://localhost:8080/health measures your code each time you open it: the tests, how much they run,
the most complex functions, the longest files, known security holes and packages with an update.
It also has a button for each package to see whether its tests notice mistakes. Nothing is stored.

## The page

You can filter and sort your applications, open a job, and change its status with a button. Every button
saves straight away. "Find new jobs" downloads the jobs of all companies and adds the best new ones.

The line at the top says how old your data is. It turns red when a download failed, when the data
is too old, or when it found much less than the time before. `internal/health/health.go`
has the limits, and the Data page shows more, such as
websites that had jobs before and now have none, and emails that fit no application.

Below a role is a link to its emails. `applog/emails.go` links each email to an application after
every "Check email", by company and role, or by the conversation it is in.

"This is wrong" saves a note in the `flags` table. Later, ask Claude Code to go through them.

In `internal/`, `applog/status.go` holds the rules (which group a row is in, what each button changes), `web/web.go`
answers the browser, `web/list.go` filters and sorts, and `web/web.html` is the page. You can click while something else runs:
`Update` in `applog/store.go` makes them wait for each other, so no change gets lost.

## How it runs online

`serve` is the app on Google Cloud Run, with the database on Neon. It asks for a Google sign-in and only lets one address in. It refuses to
start when one of these settings is missing: `PUBLIC_URL`, `ALLOWED_EMAIL`, `GOOGLE_CLIENT_ID`,
`GOOGLE_CLIENT_SECRET` and `SESSION_KEY`, a random text of 32 characters or more. A new `SESSION_KEY` signs
every browser out. `internal/login` has the rules.

`DATABASE_URL` is the address of the database. When that is on another computer, it needs
`sslmode=verify-full`, so that nobody in between can read along. `serve` does not change tables: run
`migrate` first, as the owner of the database. `Dockerfile` puts all of it in a container.

The key to Gmail is stored in the database, encrypted with `SESSION_KEY`, so after a new `SESSION_KEY` you
connect Gmail again.

### New versions

GitHub only checks what changed: `changed.sh` decides that. After every merge it does so again, and builds and
starts the app. Only when that works, and the app itself changed, it runs `deploy.sh`. That brings the tables up to date, puts the new version online and opens a page. When that
page does not work, it goes back to the old version. Only the `main` branch can do this, and GitHub has no
key to Google.

To go back to an older version by hand:

```
gcloud run revisions list --service job-finder --region europe-west3
gcloud run services update-traffic job-finder --region europe-west3 --to-revisions NAME=100
```

The next merge sends visitors to the newest version again.

## Search the whole register

`register` stores the list of sponsors, and `search` looks for their jobs pages. Each search goes
on where the last one stopped, technical company names first. The results are in
the `companies` table, and the next "Find new jobs" reads them.

Both work on the database in `DATABASE_URL`. For the real one:

```
export DATABASE_URL="$(gcloud secrets versions access latest --secret database-owner-url)"
go run ./cmd/job-finder register
go run ./cmd/job-finder search -n 500
unset DATABASE_URL
```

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

To check a company again, make its `checked_on` empty in the `companies` table and run `search`.

## How a job gets on the list

1. `boards.csv` names the companies and their job boards. Add a line to follow another company.
2. "Find new jobs" reads all boards at the same time (`internal/board`) and stores the jobs
   (`internal/joblist`). A job closes when it is gone from its board. When a board cannot be
   read, its jobs stay for a week.
3. `vacancy/place.go` drops jobs outside the Netherlands and jobs that are not technical.
4. `applog/pick.go` drops jobs that are in the log or whose level does not fit, and sorts the rest.

`roles.go` decides the kind and level of a role from its title. `names.go` decides when two
company names mean the same company. Most surprises on the list start in one of those two.

## When the log and an email disagree

Email is the best source of truth. Applications made on LinkedIn from the middle of November
were all marked as applied on 29 December 2026, so that date in the log is the day of the click.
For those rows, the app accepts results from 15 November on, and a confirmation email replaces the
date with the real one. The rule is in `internal/applog/track.go`.

The page proposes what your email says, with the email next to it, and you accept or reject it there. A rejected email never proposes a change again.

A button you click on the page still wins over older emails.

## Where your data is kept

Your applications, the companies, their jobs and your email are in the database at Neon.
`internal/database/migrations` has the tables. `boards.csv` has the boards you chose yourself. `data/` has
old files with real applications, and Git ignores it.

"Check email" stores your email in the database, and downloads each one only once.

It takes the Primary and Updates tabs of Gmail, and any email with a word such as "application"
in the subject, because some answers land in Promotions. `internal/inbox/sync.go` has the rule.

## Backups

"Make a backup" gives you a file with the whole database. The page turns red when the last one is too old.
The file is not encrypted and contains your email, so do not share it, and keep it on more than one computer.

To put one back into an empty database, set `DATABASE_URL` as above and run:

```
go run ./cmd/job-finder restore <file>
```

It refuses when the database still has applications.

## Let it read your Gmail

The app only asks for permission to read. To set this up for another Google project:

1. In [Google Cloud](https://console.cloud.google.com/), make a project and enable the Gmail API.
2. Set up the consent screen as External and publish it. In testing, Google ends the permission after 7 days.
3. Create an OAuth client of type "Web application", with `<PUBLIC_URL>/login/callback` as redirect URI.

In `internal/`, `mail/signin.go` renews the permission, `mail/gmail.go` downloads, `mail/mail.go` works out what an email means, and `applog/track.go`
works out what that changes. When it is not clear which application
an email is about, the data page lists it for you to check instead of guessing. `applog/match.go` decides that.

Google limits how many emails an app can read each minute, so "Check email" pauses when there are many.
