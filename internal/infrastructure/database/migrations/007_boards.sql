-- How reading the board of each company went, to notice when one breaks.
CREATE TABLE boards (
    company       text NOT NULL,
    kvk           text NOT NULL,
    address       text NOT NULL,
    last_jobs     integer NOT NULL,           -- the last number of jobs that was not 0
    empty_since   timestamptz,                -- set when it had jobs and then none
    failures      integer NOT NULL DEFAULT 0, -- in a row
    failing_since timestamptz,
    problem       text NOT NULL DEFAULT '',   -- of the last failure
    read_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (company, kvk)
);

-- Start with what we know, so that the next download can already compare.
INSERT INTO boards (company, kvk, address, last_jobs)
SELECT company, kvk, '', count(*) FROM jobs WHERE open GROUP BY company, kvk;
