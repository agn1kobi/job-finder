# Job finder

Finds new jobs at companies on the Dutch register of recognised sponsors, newest first,
and never shows the same job twice.

## Use it

You need Go 1.27 or newer.

```
go run . jobs             # show 15 new jobs
go run . jobs -n 5 -save  # show 5 and add them to the log, so they never come back
go run . register         # save the sponsor register to data/register.csv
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
