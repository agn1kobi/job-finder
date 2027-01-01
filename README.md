# Job finder

Finds jobs in the Netherlands at companies that can sponsor a highly skilled migrant visa, and tracks my
applications, from the list of sponsors to the final answer.

| Step | What it does | Where |
| --- | --- | --- |
| 1. Sponsors | Goes through the IND register of recognised sponsors and looks for their jobs pages | "Download the register" and "Find websites", on the Companies page |
| 2. Jobs | Downloads the jobs of all companies and saves them | "Refresh jobs" |
| 3. New ones | Picks the latest jobs with a role I want, older ones when no recent ones are left, or the ones without a date when I choose that, checks that they are still open, and adds them to my list | "Find new jobs" |
| 4. Apply | "review" reads the job and makes a question for an AI chat such as Claude, which picks a CV and writes the cover letter. I apply on the company's site and click Applied, so I never apply twice | the page |
| 5. Follow up | Reads my email and changes the list to what the companies say. An email that can be about more than one application waits for my review. An application without an answer for 30 days goes to rejected, and a later email brings it back | "Check email" |

## Use it

The app is at https://job-finder-647478851672.europe-west3.run.app, and only its owner can sign in. Click
"Connect Gmail" once. Nothing runs by itself: you click the buttons. A red line appears at the top when a
download failed or the data is too old.

"Make a backup" gives you a file with the whole database. It is not encrypted and contains your email, so do
not share it, and keep it on more than one computer.

## Change it

You need Go, Node and Docker. This uses a database to try things with, not the real one:

```
docker compose up -d --wait
npm --prefix frontend install
npm --prefix frontend run build
go run . web                  # try the app at http://localhost:8080, without a sign-in and without Gmail
go test ./...                 # run all tests
./scripts/check.sh            # what GitHub checks: format, vet, tests, coverage and dead code
```

To work on the pages, leave the app running and open http://localhost:5173 after this. It changes while you type:

```
cd frontend
npm run dev
npm test
```

[docs/design.md](docs/design.md) says where new code goes, and [docs/testing.md](docs/testing.md) which tests it needs.

## Where the code is

The pages are in `frontend/src`, and `router.ts` lists them. A click goes from there to `presentation/api`, then to a
command or query, and from there to the rules and the database.

| Package in `internal/` | What it does |
| --- | --- |
| `presentation/web` | The server: sends the Vue app, and guards it and the API |
| `presentation/api` | Answers the pages in JSON, with the commands and queries |
| `presentation/login` | Lets only the owner in |
| `application/command` | Everything that changes something |
| `application/query` | Everything that you can see. `answers.go` has what it looks like |
| `application/failure` | What kind of error it was: not found, or refused |
| `domain/application` | Your applications: the stages, which email belongs to which one, and which jobs to pick |
| `domain/company` | A company, and where its jobs are |
| `domain/vacancy` | What a job is, and which roles, companies and places fit |
| `domain/letter` | What to ask a model for a cover letter |
| `domain/mail` | What an email means |
| `domain/health` | When data is too old or strange |
| `domain/backup` | What a backup is |
| `domain/work` | Work that goes on after you close the page: when a part is done, tried again or given up |
| `infrastructure/repository` | All SQL: saves and reads what the domain has |
| `infrastructure/database`, `backup` | Connects to Postgres, makes the tables, and copies them to a file |
| `infrastructure/gmail`, `gmailkey` | Downloads from Gmail, and keeps the key to it, encrypted |
| `infrastructure/search` | Downloads the register and finds the jobs pages of sponsors |
| `infrastructure/queue` | Asks for the parts of that work: Cloud Tasks online, and the app itself on your computer |
| `infrastructure/jobsite`, `webpage` | Reads the jobs on job sites and careers pages |
| `fakeweb`, `testdb` | A small web and an empty database for tests |

When something surprises you:

| You see | Look in |
| --- | --- |
| A job that should not be there, or is missing | `roles.go` and `place.go` in `domain/vacancy`, `domain/application/pick.go` |
| Two companies taken for one | `domain/vacancy/names.go` |
| An email at the wrong application | `domain/application/match.go`, `infrastructure/repository/application_emails.go` |
| An email that is not understood | `domain/mail/mail.go`, `domain/application/track.go` |
| Work that does not go on | `application/command/work.go`, `infrastructure/queue` |
| A company without jobs | `search/search.go` and `jobsite/page.go` in `infrastructure` |

## How it runs online

The app runs on Google Cloud Run, with the database on Neon. GitHub runs the checks on every pull request.
After a merge that changes the app it runs `scripts/deploy.sh`: that brings the tables up to date, puts the new version
online, and goes back to the old one when a page does not work.

To go back by hand, until the next merge:

```
gcloud run revisions list --service job-finder --region europe-west3
gcloud run services update-traffic job-finder --region europe-west3 --to-revisions NAME=100
```

`serve` needs these settings: `DATABASE_URL`, `PUBLIC_URL`, `ALLOWED_EMAIL`, `GOOGLE_CLIENT_ID`,
`GOOGLE_CLIENT_SECRET`, `WORK_QUEUE`, the full name of a queue in Cloud Tasks, and `SESSION_KEY`, a random text of 32 characters or more. A new `SESSION_KEY` signs
every browser out, and you connect Gmail again.

For another Google project: enable the Cloud Tasks API, make a queue that does two things at once, and give the
account of the app the role Cloud Tasks Enqueuer on it. Then enable the Gmail API, set up the consent screen as External and publish it, and
make an OAuth client of type "Web application" with `<PUBLIC_URL>/login/callback` as redirect URI.

## Put a backup back

Only into a database without applications:

```
export DATABASE_URL="$(gcloud secrets versions access latest --secret database-owner-url)"
go run . restore <file>
unset DATABASE_URL
```

## What it can miss

A website is guessed from the name of the company, so some are missed and some are of another company with
the same name. The page warns you, unless the website shows the KvK number. Pages that need JavaScript to
show their jobs look empty.
