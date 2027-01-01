# Design

The rules for where code goes. The tables are in `internal/infrastructure/database/migrations`, and what is planned is in
the pinned "Plan" issue.

## Layers

| Layer | Has | Never does |
| --- | --- | --- |
| `domain` | The business rules: what an application is, which changes are allowed, what an email means. Also the interfaces of everything outside, such as `application.Repository` and `mail.Inbox` | Use the database, the internet or HTTP |
| `application` | The commands and queries: one for each use case | Know about HTML, JSON or status codes |
| `infrastructure` | The repositories with the SQL, and everything of others: Gmail, websites, job sites. It does what the interfaces in the domain say, so it can be replaced | Decide a business rule |
| `presentation` | The controllers: read the request, call one command or query, write the answer | Decide a business rule or use the database |
| Frontend | How it looks, and what you are typing | Repeat a business rule. The server says which buttons fit |

The domain knows no other layer. Application and infrastructure only know the domain. Presentation only knows
application, which takes and gives plain values. Only `main.go` knows all of them, and connects them. The rules in `.golangci.yml` check this for every
package in a layer.

They cannot see a business rule inside an SQL query, so look for that yourself: SQL loads, saves, and filters on what
the domain decided.

## Frontend

Atomic design, in `frontend/src`. Each layer only uses the ones above it in this list, and ESLint checks that:

- `atoms`: one small thing, such as a button or a lamp
- `molecules`: a few atoms with one task, such as a search field with its label
- `organisms`: a whole part of a page, such as the list. It may ask the API
- `templates`: where the parts of a page go
- `pages`: one for each address

`api` is the only place that talks to the server. After a click the page changes in place, with the answer
of the server. What you look at, such as filters, is in the address.

## Commands and queries

- A command changes something. It returns the id of what it changed or made, or why it was refused.
- A query only reads. It can skip the domain and select exactly what a screen needs.
- They are apart: `application/command` and `application/query`.
- Both use the same tables. There are no separate databases or events, because one person uses this.
- What takes minutes is a `work.Task`. The click only saves it and puts its first part in a queue (`infrastructure/queue`).
  The queue asks the server for one part at a time, and asks again after a failure. So the work goes on when the page is
  closed or a new version goes online. Each part saves what it did, and a part that was done is not done twice.

## Domain

- A rule lives on the thing it is about, so a change goes through a method such as `MoveTo`, and not by setting fields.
- One change is one transaction. What must change together is saved together.
- Names in the code are the words you see on the page.
- An application only points to its company. A company has one name, and `company_names` has the others that you or its
  emails use, so an email with any of them finds the application.
- What a company writes is the final word, so an email changes its application without asking. The rules in `match.go` find
  that application once, and the email stays there. When they cannot be sure, the email changes nothing and waits for you.
- An email from before your last change of an application does not undo that change.
- Companies, jobs and applications have a UUID (version 7) as their id, made by Postgres.
