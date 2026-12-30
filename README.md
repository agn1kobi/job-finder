# Job finder

Finds and tracks jobs in the Netherlands at companies that can sponsor a highly skilled
migrant (HSM) visa. The goal is one tool for the whole search, from the list of sponsors
to the final answer.

## The plan

| Step | What it should do | Today |
| --- | --- | --- |
| 1. Sponsors | Go through the companies on the IND register of recognised sponsors | Works for part of the list: `search` finds the jobs pages it can. In a trial, about 1 in 4 companies had one |
| 2. Roles | Pick the companies that have a role I want | Works for `boards.csv` and the companies that `search` found |
| 3. Apply | Give me links to jobs I have not applied to, and mark them so I never apply twice | Works with links: the page links to each job, I apply on the company's site and click Applied |
| 4. Follow up | Read my email to keep the status of each application up to date | Works: `mail`. Read what it found before you add `-save` |
| 5. Overview | An interface to see and sort my applications, and act on them, such as marking one as rejected when no answer comes | Works: `web`. Asking an AI for a fix from the page itself is not built yet |

The roles I want, best match first: software, frontend and DevOps, data, embedded,
PLC and SCADA. `roles.go` holds the exact rules, including which levels fit.

## Use it

You need Go 1.27 or newer.

```
go run . web              # open your applications as a page in the browser
go run . jobs             # show 15 new jobs
go run . jobs -n 5 -save  # show 5 and add them to the log, so they never come back
go run . register         # save the sponsor register to data/register.csv
go run . search -n 500    # look for the jobs pages of the next 500 sponsors
go run . mail             # show what your email says about your applications
go run . mail -save       # write that to the log
go test .                 # run all tests
```

Your log is `data/application-log.csv`. Git ignores `data/`, so put your own log there once.
Without `-save` nothing is written. Each save keeps the previous log as `application-log.csv.bak`.

## The page

`go run . web` prints an address to open, and only this computer can reach it. You can filter
and sort your applications, open a job, and change its status with a button. "Find new jobs"
does the same as `jobs -save`. Every button saves to the log straight away.

"This is wrong" saves a note in `data/flags.csv`. Later, ask Claude Code to go through that file.

`status.go` holds the rules (which group a row is in, what each button changes), `web.go`
answers the browser, and `web.html` is the page. The page also reads the log again on each
click, but do not run `mail -save` or `jobs -save` at the same moment as you click a button.

## Search the whole register

`register` saves the list of sponsors, and `search` looks for their jobs pages. Each search goes
on where the last one stopped, technical company names first. The results are in
`data/companies.csv`, and `jobs` and the page use them straight away.

For each company, `search.go` guesses the web address from the name, follows links such as
"Vacatures" and "Careers", and looks for a job site it can read (`boards.go` and `feeds.go`).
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
2. `boards.go` reads all boards at the same time and turns each format into the same `Job`.
3. `jobs.go` drops jobs outside the Netherlands and jobs that are not technical.
4. `pick.go` drops jobs that are in the log or whose level does not fit, and sorts the rest.

`roles.go` decides the kind and level of a role from its title. `names.go` decides when two
company names mean the same company. Most surprises on the list start in one of those two.

`PickCompany` is not used yet: 34 boards load in seconds, so there is no need to choose.
It is for when the list is too long to read every time.

## Let it read your Gmail

The app only asks for permission to read. You set this up once:

1. In [Google Cloud](https://console.cloud.google.com/), make a project and enable the Gmail API.
2. Set up the consent screen as External, and add your own address as a test user.
3. Create an OAuth client of type "Desktop app" and download its JSON file.
4. Save the file as `data/credentials.json` and run `go run . mail`.

While the Google project is in testing, the sign-in ends after 7 days. The app then asks again.

`gmail.go` signs in and downloads, `mail.go` works out what an email means, and `track.go`
puts the result in the log. Emails that name no role or company are listed for you to check.
