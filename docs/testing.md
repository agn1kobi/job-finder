# Testing

Each test tests one thing. Its name says what should happen.

| Kind | Tests | Uses | Where |
| --- | --- | --- | --- |
| Unit | A business rule | Only Go: no database, internet or HTTP | Next to the domain code |
| Integration | That storage saves, reads and locks correctly | A real, empty Postgres | Next to the storage code |
| Functional | A use case from request to response: the status, the answer, and what is in the database after | The real controllers, commands and a real, empty Postgres. Only the outside world is fake | Next to the controllers |
| Random input | That strange emails and pages never crash the app | Generated input | Next to the readers |
| Component | A Vue component with something to decide | A fake API | Next to the component |
| Browser | The few paths that must never break | The whole app in a real browser | In the frontend |

## Which kind to write

1. A rule with several cases gets a unit test for each case.
2. Every use case gets functional tests: it works, it is refused, and it does not exist.
3. A query with a condition, or a lock, gets an integration test.
4. A bug first gets a test that fails.

## Fakes

- Postgres is never faked. `testdb.New(t)` makes an empty database for one test and removes it after, so the
  SQL is tested too.
- Gmail, job sites and Google are always faked, with `fakeweb` or a small type in the test.
- Companies and emails are made up.
- Shared setup goes in a helper with `t.Helper()`, and test data in a builder when it has many fields.

Coverage shows what is not tested. It does not show that a test is good, so it is a minimum and not a goal.
