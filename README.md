# Job finder

Finds new jobs at companies on the Dutch register of recognised sponsors, newest first,
and never shows the same job twice. It also reads your Gmail to see how each application went.

## Use it

You need Go 1.27 or newer.

```
go run . jobs             # show 15 new jobs
go run . jobs -n 5 -save  # show 5 and add them to the log, so they never come back
go run . register         # save the sponsor register to data/register.csv
go run . mail             # show what your email says about your applications
go run . mail -save       # write that to the log
go test .                 # run all tests
```

Your log is `data/application-log.csv`. Git ignores `data/`, so put your own log there once.
Without `-save` nothing is written. Each save keeps the previous log as `application-log.csv.bak`.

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
