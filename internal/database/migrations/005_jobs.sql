-- Every job we saw on a board, also the ones that do not fit: the rules for
-- that can change.
CREATE TABLE jobs (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company    text NOT NULL,
    kvk        text NOT NULL,
    role       text NOT NULL,
    url        text NOT NULL,
    location   text NOT NULL,
    posted_on  date, -- empty when the website does not say
    first_seen timestamptz NOT NULL DEFAULT now(),
    last_seen  timestamptz NOT NULL DEFAULT now(),
    open       boolean NOT NULL DEFAULT true -- false when it is no longer on the board
);

-- What makes it the same job. md5, because a long address does not fit in an index.
CREATE UNIQUE INDEX jobs_same ON jobs (company, kvk, md5(role || ' ' || url || ' ' || location));
