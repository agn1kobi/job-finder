# Code health report, 31 December 2026

What was measured, what was done about it, and what comes next. The figures are from this day
and will not be updated: `check.sh` and the weekly mutation run show the current ones.

## What was found

| Question | Finding |
| --- | --- |
| How much do the tests run? | 69% of the statements |
| Do the tests notice mistakes? | Of small mistakes made on purpose, the tests caught 78% in `applog`, 80% in `mail` and 86% in `vacancy`. New tests brought `applog` to 89% |
| Are there god objects? | No. The biggest type, the web server, had 9 methods |
| Are files or functions too big? | One function, `run` in `main.go`. It was split |
| Do packages depend on each other in a clean way? | Yes, always downwards |
| Known security bugs in dependencies? | None |

The least tested parts are the main loop of `search`, `SignIn` for Google, and `page.go`, which
reads jobs from a company's own website.

## What runs on every pull request

Coverage may not drop below a minimum, functions and files have a maximum length, and
`depguard` says which package may use which. `go.mod` must be tidy, and govulncheck looks for
known bugs. Mutation tests are slow, so they run once a week and only report.

## What to improve, in this order

1. **Notice when data is old or wrong.** This app reads thousands of websites that can change
   any day. It would not crash: jobs would just stop to appear. Done in `internal/health`.
2. **Notice when one website breaks.** Number 1 only sees big drops. When jobs are stored in the
   database, compare each company with the time before.
3. **Count what the app cannot work out**: emails without a matching application, and websites
   that are only a guess. More of those means that the rules need work.
4. **Test the least tested parts**, starting with the Google sign-in, because it changes when the
   app goes online.
5. **When the app is online:** errors, response time, whether it can be reached, and how much of
   the free limits (database, Gmail, hosting) is used.
