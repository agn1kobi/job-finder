# Design

The rules for where code goes. The tables are in `internal/database/migrations`, and what is planned is in
the pinned "Plan" issue.

## Layers

| Layer | Decides | Never does |
| --- | --- | --- |
| Domain | The business rules: what an application is, which changes are allowed, what an email means | Use the database, the internet or HTTP |
| Commands and queries (`app`) | What you can do and see: one function for each use case | Know about HTML, JSON or status codes |
| Storage | How the domain is saved and read | Decide a business rule |
| Controllers | Read the request, call one command or query, write the answer | Decide a business rule or use the database |
| Frontend | How it looks, and what you are typing | Repeat a business rule. The server says which buttons fit |

## Commands and queries

- A command changes something. It returns the id of what it changed or made, or why it was refused.
- A query only reads. It can skip the domain and select exactly what a screen needs.
- Both use the same tables. There are no separate databases, events or message queues, because one person uses this.

## Domain

- A rule lives on the thing it is about, so a change goes through a method such as `MoveTo`, and not by setting fields.
- One change is one transaction. What must change together is saved together.
- Names in the code are the words you see on the page.
- Companies, jobs and applications have a UUID (version 7) as their id, made by Postgres.
