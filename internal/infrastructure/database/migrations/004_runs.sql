-- Each time a command fetched something, to notice when that stops working.
CREATE TABLE runs (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    command     text NOT NULL,
    started_at  timestamptz NOT NULL,
    finished_at timestamptz NOT NULL,
    found       integer NOT NULL, -- new emails, jobs or companies
    failed      integer NOT NULL, -- pages that could not be read
    problem     text NOT NULL     -- empty when it worked
);

CREATE INDEX runs_command ON runs (command, id);
