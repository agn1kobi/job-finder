# Code health

What the investigation of this code concluded: how to judge its health, and what to improve
first. Current figures are not here, because they would go stale: `./check.sh` shows the
coverage, and the "mutation" job on GitHub shows whether the tests notice mistakes.

## What to watch, and why

- **Do the tests notice mistakes?** Coverage only says that a line ran. A mutation test changes
  the line and looks whether a test fails, so trust that one more.
- **Does one part know too much?** Packages only use the ones below them, and functions and files
  have a maximum length. This stops god objects before they grow. The rules are in `.golangci.yml`.
- **Can we trust the data?** This app reads thousands of websites that can change any day. It
  would not crash: jobs would just stop to appear. So a wrong or old result is a bigger risk
  here than an error.

## What to improve, most important first

1. Notice when data is old, or much smaller than before. `internal/health` does this.
2. Test the Google sign-in. A mistake there can lock you out or leak access to your email.
3. Notice when a single website breaks, by comparing each company with the time before.
4. Count what the app cannot work out: emails without a matching application, and websites that
   are only a guess. More of those means that the rules need work.
5. Once the app is online: errors, response time, whether it can be reached, and how much of the
   free limits is used.
