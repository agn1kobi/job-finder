# Job finder

Finds new jobs at companies on the Dutch register of recognised sponsors, newest first,
and never shows the same job twice.

How it works: sponsor register, then company job boards, then drop seen jobs, then show 15.

## Steps

Each step has functions to write and tests that are ready. Run one with `go test -run Step1`.

1. `register.go`: read company names and KvK numbers from the register page.
   A useful HTML library: `go get github.com/PuerkitoBio/goquery`
2. `applog.go`: read the log and spot jobs already seen
3. `roles.go`: tell the kind and level of a role from its title
4. `pick.go`, `PickJobs`: choose the 15 to show
5. `pick.go`, `PickCompany`: look at companies with more jobs more often
6. `boards.go`: read the jobs from Greenhouse and Recruitee boards

Later: fetch many boards at the same time, add Lever and Ashby, keep only jobs in the Netherlands,
write shown jobs to the log, then add a small web page.

Your own log goes in `data/`, which git ignores.
